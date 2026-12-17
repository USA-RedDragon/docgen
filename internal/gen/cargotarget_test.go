package gen

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/USA-RedDragon/docgen/internal/cargo"
)

// targetPage holds a marker of each kind of Rust work that takes a slot: the
// read of the workspace and of a crate with the helper, a value test on a
// copy, the states hook on a copy, a doctest batch, a build and a run of an
// example and a binary, and a cargo fetch before an exec= marker.
const targetPage = "<!-- docgen:const crate=core-a name=limits::MAX_JOBS --><!-- /docgen:const -->\n\n" +
	"<!-- docgen:doc crate=core-a name=limits::check_jobs -->\n<!-- /docgen:doc -->\n\n" +
	"<!-- docgen:states crate=states-lamp type=Lamp diagram=states/lamp.svg -->\n<!-- /docgen:states -->\n\n" +
	"<!-- docgen:output crate=run-c doctest=shapes::area -->\n<!-- /docgen:output -->\n\n" +
	"<!-- docgen:output crate=run-c example=greet -->\n<!-- /docgen:output -->\n\n" +
	"<!-- docgen:usage crate=cargo-b-cli bin=demo -->\n<!-- /docgen:usage -->\n\n" +
	"<!-- docgen:output exec=\"echo ok\" -->\n<!-- /docgen:output -->\n"

// rustFixtureRoot copies the Rust fixture with no pages of its own, with the
// page p.md, and returns the root of the copy.
func rustFixtureRoot(t *testing.T, page string) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(root, os.DirFS(rustFixture)); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, "docs")); err != nil {
		t.Fatal(err)
	}
	writeTree(t, root, map[string]string{"docs/p.md": page})
	return root
}

// TestCargoTargetReuseWithOneJob runs every kind of Rust work with one slot,
// twice, with one cache of target directories. The first run builds into the
// target directory of the workspace in the cache, and the copies into theirs;
// the second run builds no binary again and writes the same page.
func TestCargoTargetReuseWithOneJob(t *testing.T) {
	t.Parallel()
	needCargo(t)
	root := rustFixtureRoot(t, targetPage)
	opts := testOptions(t)
	opts.Jobs = 1
	run := func() (string, string) {
		t.Helper()
		var log strings.Builder
		g, err := New(root, root, &log, opts)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Minute)
		defer cancel()
		if _, err := g.Run(ctx, filepath.Join(root, "docs"), true); err != nil {
			t.Fatalf("%v\n%s", err, log.String())
		}
		return read(t, root, "docs/p.md"), log.String()
	}
	first, _ := run()
	for _, want := range []string{"`8`", "Hello, world!", "```text\nok\n```", "Usage", "area"} {
		if !strings.Contains(first, want) {
			t.Errorf("page has no %q:\n%s", want, first)
		}
	}
	dir, err := cargo.CacheTargetDir(opts.CargoTargetDir, root)
	if err != nil {
		t.Fatal(err)
	}
	greet := filepath.Join(dir, "debug", "examples", "greet")
	before, err := os.Stat(greet)
	if err != nil {
		t.Fatal(err)
	}
	copies, err := filepath.Glob(filepath.Join(opts.CargoTargetDir, cargo.CopiesDirName, "*", "*"))
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(copies))
	for _, c := range copies {
		names = append(names, filepath.Base(c))
	}
	if len(names) != 2 || !slices.Contains(names, "values") {
		t.Errorf("copies %v, want values and one states copy", names)
	}
	second, log := run()
	if second != first {
		t.Errorf("the second run wrote:\n%s\nthe first:\n%s", second, first)
	}
	after, err := os.Stat(greet)
	if err != nil {
		t.Fatal(err)
	}
	if !after.ModTime().Equal(before.ModTime()) {
		t.Errorf("the second run built greet again: %v, then %v", before.ModTime(), after.ModTime())
	}
	if strings.Contains(log, "temporary directory of the run") {
		t.Errorf("the run fell back to the temporary directory:\n%s", log)
	}
	if _, err := os.Stat(filepath.Join(root, "target")); err == nil {
		t.Error("a target directory appeared in the workspace")
	}
}

// recordingCargo writes a cargo that appends its CARGO_TARGET_DIR to a file,
// and returns the paths of the program and of the file.
func recordingCargo(t *testing.T) (string, string) {
	t.Helper()
	record := filepath.Join(t.TempDir(), "dirs")
	fake := filepath.Join(t.TempDir(), "cargo")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho \"$CARGO_TARGET_DIR\" >> '"+record+"'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return fake, record
}

// fetchTargetDir runs a page with an exec= marker in the workspace at root, or
// in a new one when root is "", with opts, so that the cargo of the warm-up
// records its target directory. It returns the target directory and the log of
// the run.
func fetchTargetDir(t *testing.T, root string, opts Options) (string, string) {
	t.Helper()
	fake, record := recordingCargo(t)
	if root == "" {
		var err error
		if root, err = filepath.EvalSymlinks(t.TempDir()); err != nil {
			t.Fatal(err)
		}
		writeTree(t, root, map[string]string{"Cargo.toml": "[workspace]\nmembers = []\n", "docs/p.md": "<!-- docgen:output exec=\"echo ok\" -->\n<!-- /docgen:output -->\n"})
	}
	var log strings.Builder
	g, err := New(root, root, &log, opts)
	if err != nil {
		t.Fatal(err)
	}
	g.rust.runner.Cargo = fake
	if _, err := g.Run(t.Context(), filepath.Join(root, "docs"), false); err != nil {
		t.Fatalf("%v\n%s", err, log.String())
	}
	b, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b)), log.String()
}

func TestCargoTargetPerWorkspace(t *testing.T) {
	t.Parallel()
	opts := testOptions(t)
	one, _ := fetchTargetDir(t, "", opts)
	two, _ := fetchTargetDir(t, "", opts)
	if one == two {
		t.Errorf("two workspaces share the target directory %s", one)
	}
	for _, dir := range []string{one, two} {
		if filepath.Dir(dir) != opts.CargoTargetDir {
			t.Errorf("target directory %s is not in %s", dir, opts.CargoTargetDir)
		}
	}
}

func TestCargoTargetSameWorkspace(t *testing.T) {
	t.Parallel()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	writeTree(t, root, map[string]string{"Cargo.toml": "[workspace]\nmembers = []\n", "docs/p.md": "<!-- docgen:output exec=\"echo ok\" -->\n<!-- /docgen:output -->\n"})
	opts := testOptions(t)
	one, _ := fetchTargetDir(t, root, opts)
	two, _ := fetchTargetDir(t, root, opts)
	if one != two || filepath.Dir(one) != opts.CargoTargetDir {
		t.Errorf("two runs on one workspace used %s and %s", one, two)
	}
}

// TestCargoTargetUnwritable makes the cache of target directories read only:
// the run builds in its temporary directory and prints one notice.
func TestCargoTargetUnwritable(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes to a read-only directory")
	}
	locked := t.TempDir()
	if err := os.Chmod(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	opts := testOptions(t)
	opts.CargoTargetDir = filepath.Join(locked, "cargo-target")
	dir, log := fetchTargetDir(t, "", opts)
	if strings.HasPrefix(dir, locked) || !strings.Contains(dir, "run-") || filepath.Base(dir) != cargo.TargetDirName {
		t.Errorf("target directory %s, want the one of the session", dir)
	}
	if n := strings.Count(log, "temporary directory of the run"); n != 1 {
		t.Errorf("%d notices, want 1:\n%s", n, log)
	}
}

// TestWorkspaceCopyBusy holds the copy of a workspace as another run would:
// a copy then goes to the temporary directory of the session, with a target
// directory of its own there.
func TestWorkspaceCopyBusy(t *testing.T) {
	t.Parallel()
	if !cargo.FileLocks {
		t.Skip("no file locks on this system")
	}
	root, g := setup(t, map[string]string{"Cargo.toml": "[workspace]\nmembers = []\n"})
	g.rust.runner.Cargo = os.Args[0]
	g.rust.runner.Workspace = root
	ws := &cargo.Workspace{Root: root}
	dir, r, release, err := g.workspaceCopy(ws, "values")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if !strings.HasPrefix(dir, g.cargoCache) || r.Workspace != dir {
		t.Errorf("copy %s with the workspace %s, want one in %s", dir, r.Workspace, g.cargoCache)
	}
	busy, r2, release2, err := g.workspaceCopy(ws, "values")
	if err != nil {
		t.Fatal(err)
	}
	defer release2()
	tmp, err := g.session.TempDir()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(busy, tmp) || r2.Workspace != busy || !strings.HasPrefix(r2.CacheDir, tmp) {
		t.Errorf("busy copy %s with the workspace %s and cache %s, want them in %s", busy, r2.Workspace, r2.CacheDir, tmp)
	}
	other, _, release3, err := g.workspaceCopy(ws, "states-x")
	if err != nil {
		t.Fatal(err)
	}
	defer release3()
	if !strings.HasPrefix(other, g.cargoCache) {
		t.Errorf("copy %s, want one in %s", other, g.cargoCache)
	}
	if err := g.session.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(busy); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the copy in the session outlived it: %v", err)
	}
}

// TestWorkspaceCopyNoCargo checks that with no cargo a copy goes to the
// session, and the cache of target directories stays as it was.
func TestWorkspaceCopyNoCargo(t *testing.T) {
	t.Parallel()
	root, g := setup(t, map[string]string{"Cargo.toml": "[workspace]\nmembers = []\n"})
	g.rust.runner.Cargo = filepath.Join(t.TempDir(), "cargo")
	dir, r, release, err := g.workspaceCopy(&cargo.Workspace{Root: root}, "values")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	tmp, err := g.session.TempDir()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(dir, tmp) || r.Cargo != g.rust.runner.Cargo {
		t.Errorf("copy %s with cargo %s, want one in %s with cargo %s", dir, r.Cargo, tmp, g.rust.runner.Cargo)
	}
	if _, err := os.Stat(g.cargoCache); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the cache of target directories exists: %v", err)
	}
}
