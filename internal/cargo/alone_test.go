package cargo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeCargoBin returns the path of the cargo of fakeCargo, which TestMain
// writes before any test runs. A program written while a parallel test forks
// can fail to start with "text file busy": the forked child holds the file open
// for writing until it runs its own program (golang/go#22315).
func fakeCargoBin() string {
	return filepath.Join(os.TempDir(), fmt.Sprintf("docgen-cargo-test-%d", os.Getpid()), "cargo")
}

func TestMain(m *testing.M) {
	if sh, err := exec.LookPath("sh"); err == nil {
		bin := fakeCargoBin()
		script := "#!" + sh + "\necho \"start $1\" >>\"$DOCGEN_FAKE_LOG\"\nsleep 0.2\necho \"end $1\" >>\"$DOCGEN_FAKE_LOG\"\n"
		if err := os.MkdirAll(filepath.Dir(bin), 0o700); err != nil {
			panic(err)
		}
		if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
			panic(err)
		}
	}
	code := m.Run()
	_ = os.RemoveAll(filepath.Dir(fakeCargoBin()))
	os.Exit(code)
}

// fakeCargo returns a Runner whose cargo, from TestMain, logs the start and the
// end of each command, with its first argument, to the file log, and sleeps in
// between.
func fakeCargo(t *testing.T, log string) *Runner {
	t.Helper()
	if _, err := os.Stat(fakeCargoBin()); err != nil {
		t.Skip("no sh")
	}
	r := newRunner(t)
	r.Cargo = fakeCargoBin()
	r.Environ = []string{"PATH=" + os.Getenv("PATH"), "DOCGEN_FAKE_LOG=" + log}
	return r
}

func TestRunAloneRunsAlone(t *testing.T) {
	t.Parallel()
	log := filepath.Join(t.TempDir(), "log")
	r := fakeCargo(t, log)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if _, _, err := r.Run(t.Context(), t.TempDir(), "build"); err != nil {
				t.Error(err)
			}
		})
	}
	for range 2 {
		wg.Go(func() {
			if _, _, err := r.RunAlone(t.Context(), t.TempDir(), "doctest"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if overlaps(t, log) == 0 {
		t.Errorf("the commands of Run did not run at the same time")
	}
}

func TestExecDoesNotWaitForRunAlone(t *testing.T) {
	t.Parallel()
	log := filepath.Join(t.TempDir(), "log")
	r := fakeCargo(t, log)
	dir, err := r.TargetDir()
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := r.target.lock(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if _, _, err := r.Exec(t.Context(), t.TempDir(), r.Cargo, "program"); err != nil {
		t.Fatal(err)
	}
}

// overlaps reads the log of fakeCargo and fails t when a command of RunAlone,
// logged as doctest, ran with another command. It returns the number of starts
// of a build while another build ran.
func overlaps(t *testing.T, log string) int {
	t.Helper()
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	active := map[string]int{}
	n := 0
	for line := range strings.Lines(string(b)) {
		event, cmd, _ := strings.Cut(strings.TrimSpace(line), " ")
		if event == "end" {
			active[cmd]--
			continue
		}
		if active["doctest"] > 0 || cmd == "doctest" && active["build"] > 0 {
			t.Errorf("%s started while another command ran:\n%s", cmd, b)
			return n
		}
		active[cmd]++
		if cmd == "build" && active["build"] > 1 {
			n++
		}
	}
	return n
}

// sharedRunners returns two Runners with the fake cargo of fakeCargo and one
// target directory, in place of two docgen processes on one workspace: the
// lock of each is its own, and only the lock file is common to both.
func sharedRunners(t *testing.T, log string) (*Runner, *Runner) {
	t.Helper()
	cache := t.TempDir()
	ws := t.TempDir()
	a, b := fakeCargo(t, log), fakeCargo(t, log)
	for _, r := range []*Runner{a, b} {
		r.Workspace = ws
		r.CacheDir = cache
	}
	da, err := a.TargetDir()
	if err != nil {
		t.Fatal(err)
	}
	db, err := b.TargetDir()
	if err != nil {
		t.Fatal(err)
	}
	if da != db || !strings.HasPrefix(da, cache) {
		t.Fatalf("target directories %s and %s, want one in %s", da, db, cache)
	}
	return a, b
}

func TestRunAloneExcludesOtherProcess(t *testing.T) {
	t.Parallel()
	if !FileLocks {
		t.Skip("the lock of a target directory holds only in the process on this system")
	}
	log := filepath.Join(t.TempDir(), "log")
	a, b := sharedRunners(t, log)
	var wg sync.WaitGroup
	for i := range 4 {
		r := a
		if i%2 == 1 {
			r = b
		}
		wg.Go(func() {
			if _, _, err := r.Run(t.Context(), t.TempDir(), "build"); err != nil {
				t.Error(err)
			}
		})
	}
	for _, r := range []*Runner{a, b} {
		wg.Go(func() {
			if _, _, err := r.RunAlone(t.Context(), t.TempDir(), "doctest"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if overlaps(t, log) == 0 {
		t.Errorf("the commands of Run did not run at the same time")
	}
}

// TestRunAloneWaitsForOtherProcess holds the shared lock in one Runner and
// checks that a RunAlone of another one waits for it, and that its wait ends
// with its context.
func TestRunAloneWaitsForOtherProcess(t *testing.T) {
	t.Parallel()
	if !FileLocks {
		t.Skip("the lock of a target directory holds only in the process on this system")
	}
	log := filepath.Join(t.TempDir(), "log")
	a, b := sharedRunners(t, log)
	dir, _ := a.TargetDir()
	unlock, err := a.target.rlock(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	if _, _, err := b.RunAlone(ctx, t.TempDir(), "doctest"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("RunAlone with the shared lock held elsewhere: %v", err)
	}
	if _, _, err := b.Run(t.Context(), t.TempDir(), "build"); err != nil {
		t.Errorf("Run with the shared lock held elsewhere: %v", err)
	}
	unlock()
	if _, _, err := b.RunAlone(t.Context(), t.TempDir(), "doctest"); err != nil {
		t.Errorf("RunAlone after the release: %v", err)
	}
}

// TestOneSlot runs each command of a Runner at once with one slot, as -jobs 1
// has it: each takes the slot before the lock, so none waits for the lock with
// the slot of a holder.
func TestOneSlot(t *testing.T) {
	t.Parallel()
	log := filepath.Join(t.TempDir(), "log")
	r := fakeCargo(t, log)
	slot := make(chan struct{}, 1)
	r.Acquire = func(ctx context.Context) (func(), error) {
		select {
		case slot <- struct{}{}:
			return func() { <-slot }, nil
		case <-ctx.Done():
			return nil, context.Cause(ctx)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			if _, _, err := r.Run(ctx, t.TempDir(), "build"); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			if _, _, err := r.RunAlone(ctx, t.TempDir(), "doctest"); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			if _, _, err := r.Exec(ctx, t.TempDir(), r.Cargo, "program"); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			if _, err := r.ExecCombined(ctx, t.TempDir(), r.Cargo, "combined"); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			if _, err := r.Build(ctx, t.TempDir(), "p", "bin", "b"); err == nil || strings.Contains(err.Error(), "deadline") {
				t.Errorf("Build with the fake cargo: %v", err)
			}
		})
	}
	wg.Wait()
	_ = overlaps(t, log)
}

func TestRunTimeoutStopsACommand(t *testing.T) {
	t.Parallel()
	r := fakeCargo(t, filepath.Join(t.TempDir(), "log"))
	r.Timeout = 50 * time.Millisecond
	_, _, err := r.Run(t.Context(), t.TempDir(), "test")
	want := "stopped after the 50ms timeout; raise timeout in .docgen.yaml or with -timeout (0 for no limit)"
	if err == nil || err.Error() != want {
		t.Fatalf("err %v, want %q", err, want)
	}
	_, err = r.ExecCombined(t.Context(), t.TempDir(), r.Cargo, "test")
	if err == nil || err.Error() != want {
		t.Fatalf("ExecCombined err %v, want %q", err, want)
	}
}

func TestRunWithoutTimeoutCompletes(t *testing.T) {
	t.Parallel()
	for _, timeout := range []time.Duration{0, time.Minute} {
		log := filepath.Join(t.TempDir(), "log")
		r := fakeCargo(t, log)
		r.Timeout = timeout
		if _, _, err := r.Run(t.Context(), t.TempDir(), "test"); err != nil {
			t.Errorf("timeout %v: %v", timeout, err)
		}
		b, _ := os.ReadFile(log)
		if string(b) != "start test\nend test\n" {
			t.Errorf("timeout %v: log %q", timeout, b)
		}
	}
}
