package cargo

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/USA-RedDragon/docgen/internal/gocmd"
	"github.com/USA-RedDragon/docgen/internal/rustfixture"
)

const fixture = "../cli/testdata/rust"

func needCargo(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("cargo"); err != nil {
		t.Skip("cargo is not on PATH; install a Rust toolchain to run this test")
	}
}

func newRunner(t *testing.T) *Runner {
	t.Helper()
	s := &gocmd.Session{}
	t.Cleanup(func() { _ = s.Close() })
	return &Runner{Session: s}
}

func copyDir(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o750)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func TestOpenFixture(t *testing.T) {
	t.Parallel()
	needCargo(t)
	r := newRunner(t)
	ws, err := r.Open(t.Context(), fixture)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(ws.Packages))
	for _, p := range ws.Packages {
		names = append(names, p.Name)
	}
	want, err := rustfixture.Crates(fixture)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(names, want) {
		t.Fatalf("packages %v, want %v", names, want)
	}
	limits, err := ws.Package("limits")
	if err != nil {
		t.Fatal(err)
	}
	store, err := ws.Package("err-store")
	if err != nil {
		t.Fatal(err)
	}
	if !store.Published() || limits.Published() {
		t.Errorf("Published: err-store %v, limits %v", store.Published(), limits.Published())
	}
	if limits.Version != "0.1.0" || limits.Edition != "2024" || limits.RustVersion != "1.85" {
		t.Errorf("limits: %+v", limits)
	}
	if lib := limits.Lib(); lib == nil || filepath.Base(lib.Path) != "lib.rs" || lib.Name != "limits" {
		t.Errorf("lib target: %+v", lib)
	}
	if limits.Target("example", "show") == nil {
		t.Errorf("no example show in %+v", limits.Targets)
	}
	if len(limits.LocalDeps) != 0 {
		t.Errorf("limits deps %+v", limits.LocalDeps)
	}
	tool, err := ws.Package("tool")
	if err != nil {
		t.Fatal(err)
	}
	if tool.Version != "0.2.0" || tool.Edition != "2021" || tool.RustVersion != "" {
		t.Errorf("tool: %+v", tool)
	}
	if tool.Target("bin", "tool") == nil || tool.Lib() != nil {
		t.Errorf("tool targets: %+v", tool.Targets)
	}
	if len(tool.LocalDeps) != 1 || tool.LocalDeps[0].Name != "limits" || tool.LocalDeps[0].Kind != "normal" || tool.LocalDeps[0].Path != limits.Dir {
		t.Errorf("tool deps: %+v", tool.LocalDeps)
	}
}

func TestOpenDoesNotChangeFixture(t *testing.T) {
	t.Parallel()
	needCargo(t)
	before, err := os.ReadFile(filepath.Join(fixture, "Cargo.lock"))
	if err != nil {
		t.Fatal(err)
	}
	r := newRunner(t)
	if _, err := r.Open(t.Context(), fixture); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(fixture, "Cargo.lock"))
	if string(before) != string(after) {
		t.Error("Cargo.lock changed")
	}
	if _, err := os.Stat(filepath.Join(fixture, "target")); err == nil {
		t.Error("a target directory appeared in the fixture")
	}
}

func TestUnknownCrate(t *testing.T) {
	t.Parallel()
	needCargo(t)
	ws, err := newRunner(t).Open(t.Context(), fixture)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ws.Package("nope")
	crates, cerr := rustfixture.Crates(fixture)
	if cerr != nil {
		t.Fatal(cerr)
	}
	if err == nil || !strings.Contains(err.Error(), `"nope"`) || !strings.Contains(err.Error(), strings.Join(crates, ", ")) {
		t.Errorf("error %v", err)
	}
}

func TestNoManifest(t *testing.T) {
	t.Parallel()
	_, err := newRunner(t).Open(t.Context(), t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "no Cargo.toml") {
		t.Errorf("error %v", err)
	}
}

// TestStaleLock uses a crate with no dependencies, so that cargo reports the
// stale lock without a look at the registry, whose state can change: a yanked
// dependency stops the resolution before the --locked check.
func TestStaleLock(t *testing.T) {
	t.Parallel()
	needCargo(t)
	dir := t.TempDir()
	for name, text := range map[string]string{
		"Cargo.toml": "[package]\nname = \"stale\"\nversion = \"0.1.0\"\nedition = \"2021\"\n",
		"src/lib.rs": "",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	lock := filepath.Join(dir, "Cargo.lock")
	if err := os.WriteFile(lock, []byte("# stale\nversion = 4\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errOut, err := newRunner(t).Run(t.Context(), dir, "build", "--locked", "--offline")
	if err == nil {
		t.Fatal("build with a stale lock succeeded")
	}
	err = LockedError("cargo build", err, errOut)
	if !strings.Contains(err.Error(), "Cargo.lock is out of date") {
		t.Fatalf("error %v", err)
	}
	if b, _ := os.ReadFile(lock); string(b) != "# stale\nversion = 4\n" {
		t.Error("Cargo.lock changed")
	}
}

func TestCargoMissing(t *testing.T) {
	t.Parallel()
	r := newRunner(t)
	r.Cargo = filepath.Join(t.TempDir(), "cargo")
	_, err := r.Open(t.Context(), fixture)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error %v", err)
	}
}

func TestEnv(t *testing.T) {
	t.Parallel()
	r := newRunner(t)
	r.Environ = []string{"PATH=/bin", "CARGO_TARGET_DIR=/user/target", "CARGO_BUILD_JOBS=99"}
	r.Jobs = 3
	env, err := r.Env("X=1")
	if err != nil {
		t.Fatal(err)
	}
	tmp, _ := r.Session.TempDir()
	get := func(k string) []string {
		var out []string
		for _, e := range env {
			if v, ok := strings.CutPrefix(e, k+"="); ok {
				out = append(out, v)
			}
		}
		return out
	}
	if got, want := get("CARGO_TARGET_DIR"), []string{filepath.Join(tmp, TargetDirName)}; !slices.Equal(got, want) {
		t.Errorf("CARGO_TARGET_DIR %q, want %q", got, want)
	}
	if got := get("CARGO_BUILD_JOBS"); !slices.Equal(got, []string{"3"}) {
		t.Errorf("CARGO_BUILD_JOBS %q", got)
	}
	if got := get("X"); !slices.Equal(got, []string{"1"}) {
		t.Errorf("X %q", got)
	}
	if !strings.Contains(tmp, "run-") {
		t.Errorf("session dir %s", tmp)
	}
}

func TestBuildUsesSessionTargetDir(t *testing.T) {
	t.Parallel()
	needCargo(t)
	r := newRunner(t)
	_, errOut, err := r.Run(t.Context(), fixture, "build", "--locked", "--offline", "-p", "limits")
	if err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	tmp, _ := r.Session.TempDir()
	if _, err := os.Stat(filepath.Join(tmp, TargetDirName, "debug")); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(fixture, "target")); err == nil {
		t.Error("a target directory appeared in the fixture")
	}
}

func TestAcquire(t *testing.T) {
	t.Parallel()
	needCargo(t)
	var held, released atomic.Int32
	r := newRunner(t)
	r.Acquire = func(context.Context) (func(), error) {
		held.Add(1)
		return func() { released.Add(1) }, nil
	}
	if _, err := r.Open(t.Context(), fixture); err != nil {
		t.Fatal(err)
	}
	if held.Load() != 1 || released.Load() != 1 {
		t.Errorf("held %d, released %d", held.Load(), released.Load())
	}
	r.Acquire = func(context.Context) (func(), error) { return nil, context.Canceled }
	if _, err := r.Open(t.Context(), fixture); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v", err)
	}
}

func TestExec(t *testing.T) {
	t.Parallel()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	var held atomic.Int32
	r := newRunner(t)
	r.Environ = []string{"PATH=" + os.Getenv("PATH")}
	r.Acquire = func(context.Context) (func(), error) {
		held.Add(1)
		return func() {}, nil
	}
	out, _, err := r.Exec(t.Context(), t.TempDir(), sh, "-c", "echo $CARGO_TERM_COLOR")
	if err != nil {
		t.Fatal(err)
	}
	if out != "never\n" || held.Load() != 1 {
		t.Errorf("output %q, %d slots", out, held.Load())
	}
}

func TestCancel(t *testing.T) {
	t.Parallel()
	needCargo(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := newRunner(t).Open(ctx, fixture); err == nil {
		t.Error("no error after cancel")
	}
}

func TestPublished(t *testing.T) {
	t.Parallel()
	const meta = `{"workspace_root": "/w", "packages": [
		{"name": "open", "version": "1.0.0", "manifest_path": "/w/open/Cargo.toml", "publish": null},
		{"name": "closed", "version": "1.0.0", "manifest_path": "/w/closed/Cargo.toml", "publish": []},
		{"name": "other", "version": "1.0.0", "manifest_path": "/w/other/Cargo.toml", "publish": ["internal"]},
		{"name": "both", "version": "1.0.0", "manifest_path": "/w/both/Cargo.toml", "publish": ["internal", "crates-io"]}]}`
	ws, err := parseMetadata([]byte(meta))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"open": true, "closed": false, "other": false, "both": true} {
		p, err := ws.Package(name)
		if err != nil {
			t.Fatal(err)
		}
		if got := p.Published(); got != want {
			t.Errorf("%s: Published() = %v, want %v", name, got, want)
		}
	}
}

func TestCacheTargetDir(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	one, two := t.TempDir(), t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(one, link); err != nil {
		t.Fatal(err)
	}
	dirs := map[string]string{}
	for _, root := range []string{one, two, link, one + string(filepath.Separator) + "."} {
		dir, err := CacheTargetDir(cache, root)
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Dir(dir) != cache {
			t.Errorf("%s: target directory %s is not in %s", root, dir, cache)
		}
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			t.Errorf("%s: %v", root, err)
		}
		dirs[root] = dir
	}
	if dirs[one] == dirs[two] {
		t.Errorf("two workspaces share %s", dirs[one])
	}
	if dirs[link] != dirs[one] || dirs[one+string(filepath.Separator)+"."] != dirs[one] {
		t.Errorf("one workspace has the directories %v", dirs)
	}
	if entries, _ := os.ReadDir(dirs[one]); len(entries) != 0 {
		t.Errorf("CacheTargetDir left %v", entries)
	}
}

func TestEnvCacheTargetDir(t *testing.T) {
	t.Parallel()
	r := newRunner(t)
	r.Cargo = os.Args[0]
	r.Environ = []string{"CARGO_TARGET_DIR=/user/target", "CARGO_BUILD_TARGET_DIR=/user/target"}
	r.Workspace = t.TempDir()
	r.CacheDir = t.TempDir()
	env, err := r.Env()
	if err != nil {
		t.Fatal(err)
	}
	want, err := CacheTargetDir(r.CacheDir, r.Workspace)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, "CARGO_TARGET_DIR="); ok {
			got = append(got, v)
		}
		if strings.HasPrefix(e, "CARGO_BUILD_TARGET_DIR=") {
			t.Errorf("env has %s", e)
		}
	}
	if !slices.Equal(got, []string{want}) {
		t.Errorf("CARGO_TARGET_DIR %q, want %q", got, want)
	}
}

// TestUnwritableCacheFallsBack makes the cache of the target directories read
// only: the commands then build into the session, with one line in the log.
func TestUnwritableCacheFallsBack(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes to a read-only directory")
	}
	cache := t.TempDir()
	if err := os.Chmod(cache, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(cache, 0o700) })
	var log strings.Builder
	r := newRunner(t)
	r.Cargo = os.Args[0]
	r.Workspace = t.TempDir()
	r.CacheDir = filepath.Join(cache, "cargo-target")
	r.Log = &log
	for range 3 {
		dir, err := r.TargetDir()
		if err != nil {
			t.Fatal(err)
		}
		tmp, _ := r.Session.TempDir()
		if dir != filepath.Join(tmp, TargetDirName) {
			t.Errorf("target directory %s, want the one of the session in %s", dir, tmp)
		}
	}
	if n := strings.Count(log.String(), "\n"); n != 1 || !strings.Contains(log.String(), "temporary directory of the run") {
		t.Errorf("log %q, want one line", log.String())
	}
}

// TestNoCargoUsesNoCache checks that a Runner with no cargo makes no target
// directory in the cache.
func TestNoCargoUsesNoCache(t *testing.T) {
	t.Parallel()
	r := newRunner(t)
	r.Cargo = filepath.Join(t.TempDir(), "cargo")
	r.Workspace = t.TempDir()
	r.CacheDir = filepath.Join(t.TempDir(), "cargo-target")
	if _, err := r.Open(t.Context(), fixture); !errors.Is(err, ErrNotFound) {
		t.Errorf("error %v", err)
	}
	if _, err := r.TargetDir(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(r.CacheDir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the cache exists: %v", err)
	}
}

// TestBuildReusesCacheTargetDir builds one binary in two Runners with their own
// sessions, as two runs: the second builds nothing, so the binary keeps its
// modification time, and the workspace has no target directory.
func TestBuildReusesCacheTargetDir(t *testing.T) {
	t.Parallel()
	needCargo(t)
	ws := t.TempDir()
	for name, text := range map[string]string{
		"Cargo.toml":  "[package]\nname = \"reuse\"\nversion = \"0.1.0\"\nedition = \"2021\"\n",
		"Cargo.lock":  "version = 3\n\n[[package]]\nname = \"reuse\"\nversion = \"0.1.0\"\n",
		"src/main.rs": "fn main() {}\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(ws, name)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(ws, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cache := t.TempDir()
	build := func() (string, time.Time) {
		r := newRunner(t)
		r.Workspace = ws
		r.CacheDir = cache
		exe, err := r.Build(t.Context(), ws, "reuse", "bin", "reuse", "--offline")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(exe, cache) {
			t.Errorf("executable %s is not in %s", exe, cache)
		}
		info, err := os.Stat(exe)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Session.Close(); err != nil {
			t.Fatal(err)
		}
		return exe, info.ModTime()
	}
	exe1, mod1 := build()
	exe2, mod2 := build()
	if exe1 != exe2 || !mod1.Equal(mod2) {
		t.Errorf("the second build made %s at %v, the first %s at %v", exe2, mod2, exe1, mod1)
	}
	if _, err := os.Stat(filepath.Join(ws, "target")); err == nil {
		t.Error("a target directory appeared in the workspace")
	}
}
