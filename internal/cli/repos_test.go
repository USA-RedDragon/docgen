package cli

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// gitEnv returns the environment of the git commands that make the test
// repositories: no config of the user, and fixed names and dates.
func gitEnv() []string {
	return append(os.Environ(),
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=N0CALL", "GIT_AUTHOR_EMAIL=n0call@example.com",
		"GIT_COMMITTER_NAME=N0CALL", "GIT_COMMITTER_EMAIL=n0call@example.com",
		"GIT_AUTHOR_DATE=2026-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2026-01-01T00:00:00Z",
	)
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	cmd.Env = gitEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// An upstream is a repository that the tests fetch: a work tree and the bare
// repository that it pushes to.
type upstream struct {
	work string
	bare string
}

func newUpstream(t *testing.T) upstream {
	t.Helper()
	dir := t.TempDir()
	u := upstream{work: filepath.Join(dir, "work"), bare: filepath.Join(dir, "up.git")}
	git(t, dir, "init", "-q", "--bare", "-b", "main", u.bare)
	git(t, dir, "init", "-q", "-b", "main", u.work)
	git(t, u.work, "remote", "add", "origin", u.bare)
	return u
}

func (u upstream) url() string {
	return "file://" + filepath.ToSlash(u.bare)
}

// commit writes files to the work tree, commits, tags the commit when tag is
// not "", pushes, and returns the SHA of the commit.
func (u upstream) commit(t *testing.T, files map[string]string, tag string) string {
	t.Helper()
	writeTree(t, u.work, files)
	git(t, u.work, "add", "-A")
	git(t, u.work, "commit", "-q", "-m", "change")
	if tag != "" {
		git(t, u.work, "tag", "-a", "-m", tag, tag)
	}
	git(t, u.work, "push", "-q", "--follow-tags", "origin", "main")
	return git(t, u.work, "rev-parse", "HEAD")
}

// docgenIn runs docgen in dir with a repo cache of its own, cache.
func docgenIn(t *testing.T, dir, cache string, args ...string) (int, string) {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	opts := testOptions(t)
	opts.repoCacheDir = cache
	rc := runTo(t.Context(), dir, args, os.Stdout, f, opts)
	b, _ := os.ReadFile(f.Name())
	return rc, string(b)
}

func limFile(n string) map[string]string {
	return map[string]string{
		"go.mod":     "module example.com/up\n\ngo 1.24\n",
		"lim/lim.go": "// Package lim holds limits.\npackage lim\n\n// Max is the most.\nconst Max = " + n + "\n",
	}
}

func repoEntry(name, url, key, ref string) string {
	return "  " + name + ":\n    url: " + url + "\n    " + key + ": " + ref + "\n"
}

func TestRepoRefs(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	first := u.commit(t, limFile("1"), "v1.0.0")
	second := u.commit(t, limFile("2"), "")
	config := "repos:\n" + repoEntry("tag", u.url(), "ref", "v1.0.0") + repoEntry("sha", u.url(), "ref", first) + repoEntry("tip", u.url(), "branch", "main")
	page := "- <!-- docgen:const repo=tag pkg=lim name=Max --><!-- /docgen:const -->\n" +
		"- <!-- docgen:const repo=sha pkg=lim name=Max --><!-- /docgen:const -->\n" +
		"- <!-- docgen:const repo=tip pkg=lim name=Max --><!-- /docgen:const -->\n"
	root := writeRepo(t, map[string]string{".docgen.yaml": config, "docs/p.md": page})
	cache := t.TempDir()
	if rc, log := docgenIn(t, root, cache, "update"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	wantIn(t, readPage(t, root, "docs/p.md"), "repo=tag pkg=lim name=Max -->`1`", "repo=sha pkg=lim name=Max -->`1`", "repo=tip pkg=lim name=Max -->`2`")
	if rc, log := docgenIn(t, root, cache, "check"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	u.commit(t, limFile("3"), "")
	rc, log := docgenIn(t, root, cache, "check")
	if rc != 1 {
		t.Fatalf("check after a push: rc %d, log:\n%s", rc, log)
	}
	wantIn(t, log, "stale: docs/p.md:3: docgen:const repo=tip")
	wantNotIn(t, log, "docs/p.md:1:", "docs/p.md:2:")
	writeTree(t, root, map[string]string{".docgen.yaml": strings.Replace(config, first, second, 1)})
	rc, log = docgenIn(t, root, cache, "check")
	if rc != 1 {
		t.Fatalf("check after a new pin: rc %d, log:\n%s", rc, log)
	}
	wantIn(t, log, "stale: docs/p.md:2: docgen:const repo=sha")
}

func TestRepoOffline(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	sha := u.commit(t, limFile("1"), "v1.0.0")
	config := "repos:\n" + repoEntry("tag", u.url(), "ref", "v1.0.0") + repoEntry("tip", u.url(), "branch", "main")
	page := "- <!-- docgen:const repo=tag pkg=lim name=Max --><!-- /docgen:const -->\n- <!-- docgen:const repo=tip pkg=lim name=Max --><!-- /docgen:const -->\n"
	root := writeRepo(t, map[string]string{".docgen.yaml": config, "docs/p.md": page})
	cache := t.TempDir()
	rc, log := docgenIn(t, root, cache, "update", "-offline")
	if rc != 1 {
		t.Fatalf("offline with no cache: rc %d, log:\n%s", rc, log)
	}
	wantIn(t, log, "repo tag ("+u.url()+"): tag v1.0.0 is not in the cache, and DOCGEN_OFFLINE is set", "repo tip ("+u.url()+"): branch main is not in the cache")
	if rc, log := docgenIn(t, root, cache, "update"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	u.commit(t, limFile("2"), "")
	rc, log = docgenIn(t, root, cache, "check", "-offline")
	if rc != 0 {
		t.Fatalf("offline with a cache: rc %d, log:\n%s", rc, log)
	}
	wantIn(t, log, "docgen: DOCGEN_OFFLINE is set, so branch main of "+u.url()+" is the cached tip "+sha+"\n")
}

func TestRepoNames(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	u.commit(t, limFile("1"), "v1.0.0")
	marker := "<!-- docgen:const repo=nope pkg=lim name=Max --><!-- /docgen:const -->\n"
	for _, c := range []struct{ config, page, want string }{
		{"", marker, "no repo nope; the repos setting of .docgen.yaml has no entry"},
		{"repos:\n" + repoEntry("b", u.url(), "ref", "v1.0.0") + repoEntry("a", u.url(), "branch", "main"), marker, "no repo nope in the repos setting of .docgen.yaml; the names are a, b"},
		{"vars:\n  v: x\n", "<!-- docgen:var repo=a name=v --><!-- /docgen:var -->\n", "docgen:var takes no repo=: its values come from the vars of the config file"},
		{"vars:\n  v: x\n", "<!-- docgen:text repo=a text={v} --><!-- /docgen:text -->\n", "docgen:text takes no repo="},
		{"repos:\n" + repoEntry("a", u.url(), "ref", "v1") + "    branch: main\n", marker, "repos: a: has both ref: and branch:; give one"},
		{"repos:\n  a:\n    ref: v1\n", marker, "repos: a: url is required"},
		{"repos:\n  a b:\n    url: x\n    ref: v1\n", marker, `repo name "a b" is not valid`},
		{"repos:\n" + repoEntry("a", u.url(), "ref", "v1") + "    mount:\n      ../x/: x/\n", marker, `repos: a: mount: key "../x/" leaves the repository`},
		{"repos:\n" + repoEntry("a", u.url(), "ref", "v1") + "    mount:\n      docs/: x.md\n", marker, "repos: a: mount: docs/ is a directory, so its value x.md must end in /"},
		{"repos:\n" + repoEntry("a", u.url(), "ref", "v1") + "    mount:\n      docs/: x/\n      docs/: y/\n", marker, `mapping key "docs/" already defined`},
		{"repos:\n" + repoEntry("a", u.url(), "ref", "v1") + "    mount:\n      docs: x\n      docs/: y/\n", marker, "repos: a: mount: keys docs and docs/ name one path; give one"},
	} {
		root := writeRepo(t, map[string]string{".docgen.yaml": c.config, "docs/p.md": c.page})
		rc, log := docgenIn(t, root, t.TempDir(), "check")
		if rc != 1 {
			t.Fatalf("%q: rc %d, log:\n%s", c.config, rc, log)
		}
		wantIn(t, log, c.want)
	}
}

func TestUnusedRepo(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	u.commit(t, limFile("1"), "v1.0.0")
	config := "repos:\n" + repoEntry("used", u.url(), "ref", "v1.0.0") + repoEntry("idle", u.url(), "ref", "v1.0.0")
	root := writeRepo(t, map[string]string{".docgen.yaml": config, "docs/p.md": "<!-- docgen:const repo=used pkg=lim name=Max --><!-- /docgen:const -->\n"})
	cache := t.TempDir()
	if rc, log := docgenIn(t, root, cache, "update"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	rc, log := docgenIn(t, root, cache, "check")
	if rc != 1 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	wantIn(t, log, "unused: .docgen.yaml: repo idle\n")
	wantNotIn(t, log, "repo used\n")
}

func TestRepoRust(t *testing.T) {
	t.Parallel()
	needCargo(t)
	u := newUpstream(t)
	if err := os.CopyFS(u.work, os.DirFS("testdata/rust")); err != nil {
		t.Fatal(err)
	}
	sha := u.commit(t, nil, "v1.0.0")
	config := "repos:\n" + repoEntry("rs", u.url(), "ref", "v1.0.0")
	page := "Jobs: <!-- docgen:const repo=rs crate=core-a name=limits::MAX_JOBS --><!-- /docgen:const -->\n\n" +
		"<!-- docgen:usage repo=rs crate=cargo-b-cli --><!-- /docgen:usage -->\n"
	root := writeRepo(t, map[string]string{".docgen.yaml": config, "docs/p.md": page})
	cache := t.TempDir()
	if rc, log := docgenIn(t, root, cache, "update"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	got := readPage(t, root, "docs/p.md")
	wantIn(t, got, "name=limits::MAX_JOBS -->`", "crate=cargo-b-cli -->\n```text\n")
	if rc, log := docgenIn(t, root, cache, "check"); rc != 0 {
		t.Fatalf("rc %d, log:\n%s", rc, log)
	}
	tracked := strings.Split(git(t, u.work, "ls-files"), "\n")
	var files []string
	var dir string
	err := filepath.WalkDir(cache, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == sha {
			dir = p
		}
		if dir != "" && strings.HasPrefix(p, dir+string(filepath.Separator)) && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	slices.Sort(tracked)
	if !slices.Equal(files, tracked) {
		t.Errorf("the checkout changed:\n%q\nwant\n%q", files, tracked)
	}
}
