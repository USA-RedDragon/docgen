package gen

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const depModule = "example.com/dep"

// fileProxy writes a GOPROXY directory with the one version v1.0.0 of
// depModule, a package that exports Name, and returns its file:// URL.
func fileProxy(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	v := filepath.Join(dir, filepath.FromSlash(depModule), "@v")
	if err := os.MkdirAll(v, 0o755); err != nil {
		t.Fatal(err)
	}
	mod := "module " + depModule + "\n\ngo 1.24.0\n"
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, text := range map[string]string{
		"go.mod": mod,
		"dep.go": "package dep\n\nconst Name = \"dep\"\n",
	} {
		w, err := zw.Create(depModule + "@v1.0.0/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, text); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"list":        []byte("v1.0.0\n"),
		"v1.0.0.info": []byte(`{"Version":"v1.0.0","Time":"2020-01-01T00:00:00Z"}`),
		"v1.0.0.mod":  []byte(mod),
		"v1.0.0.zip":  buf.Bytes(),
	} {
		if err := os.WriteFile(filepath.Join(v, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return "file://" + filepath.ToSlash(dir)
}

// coldCache returns an empty module cache directory.
func coldCache(t *testing.T) string {
	t.Helper()
	cache := t.TempDir()
	t.Cleanup(func() {
		_ = filepath.WalkDir(cache, func(p string, d os.DirEntry, err error) error {
			if err == nil && d.IsDir() {
				_ = os.Chmod(p, 0o755)
			}
			return nil
		})
	})
	return cache
}

const depMain = "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\n\t\"" + depModule + "\"\n)\n\nfunc main() {\n\tfmt.Println(dep.Name)\n\tos.Exit(1)\n}\n"

const depRequire = "module example.com/w\n\ngo 1.24.0\n\nrequire " + depModule + " v1.0.0\n"

func execPage(command string) string {
	return "<!-- docgen:output exec=\"" + command + "\" exit=1 -->\n<!-- /docgen:output -->\n"
}

// goEnviron returns the environment of the process for go commands that use
// the module cache at cache, the proxy at proxy and the GOFLAGS value flags.
func goEnviron(cache, proxy, flags string) []string {
	drop := []string{"GOPROXY", "GOMODCACHE", "GOSUMDB", "GOFLAGS", "GOWORK"}
	var env []string
	for _, e := range os.Environ() {
		k, _, _ := strings.Cut(e, "=")
		if !slices.Contains(drop, k) {
			env = append(env, e)
		}
	}
	return append(env, "GOPROXY="+proxy, "GOMODCACHE="+cache, "GOSUMDB=off", "GOFLAGS="+flags, "GOWORK=")
}

func runExec(t *testing.T, files map[string]string, opts Options) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	writeTree(t, root, files)
	opts.RustHelperDir = filepath.Join(t.TempDir(), "rust-helper")
	opts.CargoTargetDir = filepath.Join(t.TempDir(), "cargo-target")
	var log strings.Builder
	g, err := New(root, root, &log, opts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.Run(t.Context(), filepath.Join(root, "docs"), true); err != nil {
		t.Fatalf("%v\n%s", err, log.String())
	}
	return read(t, root, "docs/p.md")
}

func depTree(command string) map[string]string {
	return map[string]string{
		"go.mod":    depRequire,
		"main.go":   depMain,
		"docs/p.md": execPage(command),
	}
}

func TestExecWarmsGoModules(t *testing.T) {
	t.Parallel()
	cache := coldCache(t)
	environ := goEnviron(cache, fileProxy(t), "-mod=mod")
	got := runExec(t, depTree("go run ."), Options{GoEnviron: environ})
	if strings.Contains(got, "go: downloading") {
		t.Errorf("a cold cache showed a download line:\n%s", got)
	}
	if !strings.Contains(got, "\ndep\n") {
		t.Errorf("the program did not run:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(cache, "cache", "download", "example.com", "dep", "@v", "v1.0.0.zip")); err != nil {
		t.Error(err)
	}
}

func TestExecOfflineSkipsWarmUp(t *testing.T) {
	t.Parallel()
	cache := coldCache(t)
	environ := goEnviron(cache, fileProxy(t), "-mod=mod")
	got := runExec(t, depTree("go run ."), Options{GoEnviron: environ, Offline: true})
	if !strings.Contains(got, "go: downloading "+depModule+" v1.0.0") {
		t.Errorf("offline warmed the cache:\n%s", got)
	}
}

func TestExecWarmsWorkspace(t *testing.T) {
	t.Parallel()
	cache := coldCache(t)
	environ := goEnviron(cache, fileProxy(t), "")
	files := depTree("cd tool && go run .")
	files["go.mod"] = goModText
	files["go.work"] = "go 1.24.0\n\nuse (\n\t.\n\t./tool\n)\n"
	files["tool/go.mod"] = "module example.com/tool\n\ngo 1.24.0\n\nrequire " + depModule + " v1.0.0\n"
	files["tool/main.go"] = depMain
	delete(files, "main.go")
	got := runExec(t, files, Options{GoEnviron: environ})
	if strings.Contains(got, "go: downloading") || !strings.Contains(got, "\ndep\n") {
		t.Errorf("workspace:\n%s", got)
	}
}

func TestExecWarmUpFailureIsWarning(t *testing.T) {
	t.Parallel()
	cache := coldCache(t)
	environ := goEnviron(cache, "file://"+filepath.ToSlash(t.TempDir()), "-mod=mod")
	files := depTree("echo ok >&2; exit 1")
	got := runExec(t, files, Options{GoEnviron: environ})
	if !strings.Contains(got, "ok") {
		t.Errorf("the command did not run:\n%s", got)
	}
}

func TestExecWarmsCargo(t *testing.T) {
	t.Parallel()
	record := filepath.Join(t.TempDir(), "calls")
	fake := filepath.Join(t.TempDir(), "cargo")
	script := "#!/bin/sh\necho \"$@\" >> '" + record + "'\n"
	if err := os.WriteFile(fake, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	two := "<!-- docgen:output exec=\"cat " + record + "; exit 1\" exit=1 -->\n<!-- /docgen:output -->\n" +
		"<!-- docgen:output exec=\"echo b; exit 1\" exit=1 -->\n<!-- /docgen:output -->\n"
	writeTree(t, root, map[string]string{"Cargo.toml": "[workspace]\nmembers = []\n", "docs/p.md": two})
	g := generator(t, root)
	g.rust.runner.Cargo = fake
	if _, err := g.Run(t.Context(), filepath.Join(root, "docs"), true); err != nil {
		t.Fatal(err)
	}
	if got := read(t, root, "docs/p.md"); !strings.Contains(got, "```text\nfetch --locked\n```") {
		t.Errorf("fetch did not run once before the exec:\n%s", got)
	}
}

// TestExecWarmsCargoWithOneJob runs the cargo warm-up with one slot. The cargo
// runner takes the slot of each command, so the warm-up must not hold one
// around it.
func TestExecWarmsCargoWithOneJob(t *testing.T) {
	t.Parallel()
	record := filepath.Join(t.TempDir(), "calls")
	fake := filepath.Join(t.TempDir(), "cargo")
	script := "#!/bin/sh\necho \"$@\" >> '" + record + "'\n"
	if err := os.WriteFile(fake, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	page := "<!-- docgen:output exec=\"cat " + record + "\" -->\n<!-- /docgen:output -->\n"
	writeTree(t, root, map[string]string{"go.mod": goModText, "Cargo.toml": "[workspace]\nmembers = []\n", "docs/p.md": page})
	opts := testOptions(t)
	opts.Jobs = 1
	g, err := New(root, root, io.Discard, opts)
	if err != nil {
		t.Fatal(err)
	}
	g.rust.runner.Cargo = fake
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	if _, err := g.Run(ctx, filepath.Join(root, "docs"), true); err != nil {
		t.Fatal(err)
	}
	if got := read(t, root, "docs/p.md"); !strings.Contains(got, "fetch --locked") {
		t.Errorf("fetch did not run:\n%s", got)
	}
}

func TestExecOfflineSkipsCargo(t *testing.T) {
	t.Parallel()
	record := filepath.Join(t.TempDir(), "calls")
	fake := filepath.Join(t.TempDir(), "cargo")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho \"$@\" >> '"+record+"'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	writeTree(t, root, map[string]string{"Cargo.toml": "[workspace]\nmembers = []\n", "docs/p.md": execPage("echo x; exit 1")})
	opts := testOptions(t)
	opts.Offline = true
	g, err := New(root, root, io.Discard, opts)
	if err != nil {
		t.Fatal(err)
	}
	g.rust.runner.Cargo = fake
	if _, err := g.Run(t.Context(), filepath.Join(root, "docs"), true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(record); err == nil {
		t.Error("offline ran cargo")
	}
	if _, err := os.Stat(opts.CargoTargetDir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a run with no cargo command made the cache of target directories: %v", err)
	}
}
