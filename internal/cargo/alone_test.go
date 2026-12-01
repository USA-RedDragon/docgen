package cargo

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// fakeCargo writes a cargo that logs the start and the end of each command,
// with its first argument, to the file log, and sleeps in between.
func fakeCargo(t *testing.T, log string) *Runner {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	bin := filepath.Join(t.TempDir(), "cargo")
	script := "#!" + sh + "\necho \"start $1\" >>\"$DOCGEN_FAKE_LOG\"\nsleep 0.2\necho \"end $1\" >>\"$DOCGEN_FAKE_LOG\"\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	r := newRunner(t)
	r.Cargo = bin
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
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	active := map[string]int{}
	overlaps := 0
	for line := range strings.Lines(string(b)) {
		event, cmd, _ := strings.Cut(strings.TrimSpace(line), " ")
		if event == "end" {
			active[cmd]--
			continue
		}
		if active["doctest"] > 0 || cmd == "doctest" && active["build"] > 0 {
			t.Errorf("%s started while another command ran:\n%s", cmd, b)
			return
		}
		active[cmd]++
		if cmd == "build" && active["build"] > 1 {
			overlaps++
		}
	}
	if overlaps == 0 {
		t.Errorf("the commands of Run did not run at the same time:\n%s", b)
	}
}

func TestExecDoesNotWaitForRunAlone(t *testing.T) {
	t.Parallel()
	log := filepath.Join(t.TempDir(), "log")
	r := fakeCargo(t, log)
	r.target.Lock()
	defer r.target.Unlock()
	if _, _, err := r.Exec(t.Context(), t.TempDir(), r.Cargo, "program"); err != nil {
		t.Fatal(err)
	}
}
