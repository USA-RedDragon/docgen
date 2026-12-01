package remote

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// gitEnv returns the environment of the git commands that make the test
// repositories: no config of the user, and fixed names and dates.
func gitEnv() []string {
	return []string{
		"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=N0CALL", "GIT_AUTHOR_EMAIL=n0call@example.com",
		"GIT_COMMITTER_NAME=N0CALL", "GIT_COMMITTER_EMAIL=n0call@example.com",
		"GIT_AUTHOR_DATE=2026-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2026-01-01T00:00:00Z",
	}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), gitEnv()...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// upstream holds a work tree and the bare repository that it pushes to.
type upstream struct {
	work string
	bare string
}

func (u upstream) url() string {
	return "file://" + filepath.ToSlash(u.bare)
}

// commit writes the files of the map to the work tree, commits them and pushes
// main and the tags. It returns the SHA of the commit.
func (u upstream) commit(t *testing.T, files map[string]string, tag string) string {
	t.Helper()
	for name, text := range files {
		p := filepath.Join(u.work, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git(t, u.work, "add", "-A")
	git(t, u.work, "commit", "-q", "-m", "change")
	if tag != "" {
		git(t, u.work, "tag", "-a", "-m", tag, tag)
	}
	git(t, u.work, "push", "-q", "--follow-tags", "origin", "main")
	return git(t, u.work, "rev-parse", "HEAD")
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

func readA(t *testing.T, co Checkout) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(co.Dir, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestFetchTag(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	sha := u.commit(t, map[string]string{"a.txt": "one\n"}, "v1.0.0")
	u.commit(t, map[string]string{"a.txt": "two\n"}, "")
	cache := t.TempDir()
	f := &Fetcher{CacheDir: cache}
	co, err := f.Fetch(t.Context(), "up", Repo{URL: u.url(), Ref: "v1.0.0"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if co.SHA != sha || readA(t, co) != "one\n" {
		t.Errorf("checkout %s with %q, want %s", co.SHA, readA(t, co), sha)
	}
	if _, err := os.Stat(filepath.Join(co.Dir, ".git")); err == nil {
		t.Error("the checkout has a .git")
	}
	if err := os.RemoveAll(u.bare); err != nil {
		t.Fatal(err)
	}
	again, err := (&Fetcher{CacheDir: cache}).Fetch(t.Context(), "up", Repo{URL: u.url(), Ref: "v1.0.0"}, "")
	if err != nil {
		t.Fatalf("a cached tag reads the network: %v", err)
	}
	if again != co {
		t.Errorf("second checkout %+v, want %+v", again, co)
	}
}

func TestFetchSHA(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	sha := u.commit(t, map[string]string{"a.txt": "one\n"}, "")
	u.commit(t, map[string]string{"a.txt": "two\n"}, "")
	co, err := (&Fetcher{CacheDir: t.TempDir()}).Fetch(t.Context(), "up", Repo{URL: u.url(), Ref: sha}, "")
	if err != nil {
		t.Fatal(err)
	}
	if co.SHA != sha || readA(t, co) != "one\n" {
		t.Errorf("checkout %s with %q", co.SHA, readA(t, co))
	}
}

func TestFetchBranchMoves(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	first := u.commit(t, map[string]string{"a.txt": "one\n"}, "")
	cache := t.TempDir()
	r := Repo{URL: u.url(), Branch: "main"}
	co, err := (&Fetcher{CacheDir: cache}).Fetch(t.Context(), "up", r, "")
	if err != nil {
		t.Fatal(err)
	}
	if co.SHA != first {
		t.Fatalf("tip %s, want %s", co.SHA, first)
	}
	second := u.commit(t, map[string]string{"a.txt": "two\n"}, "")
	co, err = (&Fetcher{CacheDir: cache}).Fetch(t.Context(), "up", r, "")
	if err != nil {
		t.Fatal(err)
	}
	if co.SHA != second || readA(t, co) != "two\n" {
		t.Errorf("tip %s with %q, want %s", co.SHA, readA(t, co), second)
	}
}

func TestFetchOffline(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	sha := u.commit(t, map[string]string{"a.txt": "one\n"}, "v1.0.0")
	cache := t.TempDir()
	for _, r := range []Repo{{URL: u.url(), Ref: "v1.0.0"}, {URL: u.url(), Ref: sha}, {URL: u.url(), Branch: "main"}} {
		_, err := (&Fetcher{CacheDir: cache, Offline: true}).Fetch(t.Context(), "up", r, "")
		if err == nil || !strings.Contains(err.Error(), "is not in the cache, and DOCGEN_OFFLINE is set") || !strings.Contains(err.Error(), "repo up ("+u.url()+")") {
			t.Errorf("%+v offline with no cache: %v", r, err)
		}
	}
	for _, r := range []Repo{{URL: u.url(), Ref: "v1.0.0"}, {URL: u.url(), Branch: "main"}} {
		if _, err := (&Fetcher{CacheDir: cache}).Fetch(t.Context(), "up", r, ""); err != nil {
			t.Fatal(err)
		}
	}
	u.commit(t, map[string]string{"a.txt": "two\n"}, "")
	if err := os.RemoveAll(u.bare); err != nil {
		t.Fatal(err)
	}
	for _, r := range []Repo{{URL: u.url(), Ref: "v1.0.0"}, {URL: u.url(), Ref: sha}, {URL: u.url(), Branch: "main"}} {
		var log bytes.Buffer
		co, err := (&Fetcher{CacheDir: cache, Offline: true, Log: &log}).Fetch(t.Context(), "up", r, "")
		if err != nil {
			t.Fatalf("%+v offline with a cache: %v", r, err)
		}
		if co.SHA != sha {
			t.Errorf("%+v offline: %s, want %s", r, co.SHA, sha)
		}
		notice := "docgen: DOCGEN_OFFLINE is set, so branch main of " + u.url() + " is the cached tip " + sha + "\n"
		if r.Branch != "" && log.String() != notice {
			t.Errorf("notice %q, want %q", log.String(), notice)
		}
	}
}

func TestFetchConcurrent(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	sha := u.commit(t, map[string]string{"a.txt": "one\n"}, "v1.0.0")
	cache := t.TempDir()
	var wg sync.WaitGroup
	errs := make([]error, 6)
	dirs := make([]string, len(errs))
	for i := range errs {
		wg.Go(func() {
			co, err := (&Fetcher{CacheDir: cache}).Fetch(t.Context(), "up", Repo{URL: u.url(), Ref: "v1.0.0"}, "")
			errs[i], dirs[i] = err, co.Dir
		})
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Base(dirs[i]) != sha {
			t.Errorf("checkout %s", dirs[i])
		}
	}
	entries, err := os.ReadDir(filepath.Dir(dirs[0]))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != sha && e.Name() != "tags" {
			t.Errorf("left over in the cache: %s", e.Name())
		}
	}
}

func TestFetchOnce(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	u.commit(t, map[string]string{"a.txt": "one\n"}, "")
	f := &Fetcher{CacheDir: t.TempDir()}
	r := Repo{URL: u.url(), Branch: "main"}
	first, err := f.Fetch(t.Context(), "up", r, "")
	if err != nil {
		t.Fatal(err)
	}
	second := u.commit(t, map[string]string{"a.txt": "two\n"}, "")
	again, err := f.Fetch(t.Context(), "other", r, "")
	if err != nil {
		t.Fatal(err)
	}
	if again != first || again.SHA == second {
		t.Errorf("one run fetched the branch twice: %s then %s", first.SHA, again.SHA)
	}
}

func TestFetchLocalPath(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	sha := u.commit(t, map[string]string{"a.txt": "one\n"}, "v1.0.0")
	cache, temp := t.TempDir(), t.TempDir()
	f := &Fetcher{CacheDir: cache, Offline: true, TempDir: func() (string, error) { return temp, nil }}
	co, err := f.Fetch(t.Context(), "up", Repo{URL: "up.git", Ref: "v1.0.0"}, filepath.Dir(u.bare))
	if err != nil {
		t.Fatal(err)
	}
	if co.SHA != sha || !strings.HasPrefix(co.Dir, temp) {
		t.Errorf("checkout %+v, want %s in %s", co, sha, temp)
	}
	if entries, _ := os.ReadDir(cache); len(entries) != 0 {
		t.Errorf("a local path is in the cache: %v", entries)
	}
}

func TestFetchErrors(t *testing.T) {
	t.Parallel()
	u := newUpstream(t)
	u.commit(t, map[string]string{"a.txt": "one\n"}, "v1.0.0")
	cases := []struct {
		name string
		f    *Fetcher
		r    Repo
		want string
	}{
		{"no tag", &Fetcher{}, Repo{URL: u.url(), Ref: "v9"}, "repo up (" + u.url() + "): no tag v9; for a branch, give branch: v9 instead of ref:"},
		{"no branch", &Fetcher{}, Repo{URL: u.url(), Branch: "dev"}, "no branch dev"},
		{"no git", &Fetcher{Git: "docgen-no-such-git"}, Repo{URL: u.url(), Ref: "v1.0.0"}, "fetching a repository needs git on PATH"},
		{"no repository", &Fetcher{}, Repo{URL: u.url() + "-missing", Ref: "v1.0.0"}, "git ls-remote: exit status"},
		{"short SHA", &Fetcher{}, Repo{URL: u.url(), Ref: "abc1234"}, "looks like a short commit SHA"},
		{"both", &Fetcher{}, Repo{URL: u.url(), Ref: "v1", Branch: "main"}, "has both ref: and branch:"},
	}
	for _, c := range cases {
		c.f.CacheDir = t.TempDir()
		_, err := c.f.Fetch(t.Context(), "up", c.r, "")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
}

func TestRedact(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"https://x-access-token:secret@github.com/o/r": "https://x-access-token:xxxxx@github.com/o/r",
		"https://github.com/o/r":                       "https://github.com/o/r",
		"git@github.com:o/r.git":                       "git@github.com:o/r.git",
	} {
		if got := Redact(in); got != want {
			t.Errorf("Redact(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWebBase(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		r    Repo
		want string
	}{
		{Repo{URL: "https://github.com/o/r.git"}, "https://github.com/o/r"},
		{Repo{URL: "git@github.com:o/r.git"}, "https://github.com/o/r"},
		{Repo{URL: "ssh://git@github.com/o/r"}, "https://github.com/o/r"},
		{Repo{URL: "https://gitlab.com/o/r"}, ""},
		{Repo{URL: "https://gitlab.com/o/r", Web: "https://git.example.com/o/r/"}, "https://git.example.com/o/r"},
	} {
		if got := c.r.WebBase(); got != c.want {
			t.Errorf("%+v: %q, want %q", c.r, got, c.want)
		}
	}
}

func TestLocal(t *testing.T) {
	t.Parallel()
	for u, want := range map[string]bool{
		"up.bundle":              true,
		"../up.git":              true,
		"/srv/up.git":            true,
		"file:///srv/up.git":     false,
		"https://github.com/o/r": false,
		"git@github.com:o/r.git": false,
		"host:path/r.git":        false,
	} {
		if got := Local(u); got != want {
			t.Errorf("Local(%q) = %v", u, got)
		}
	}
}

func TestModuleSetting(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if got := ModuleSetting(dir); got != "" {
		t.Errorf("no file: %q", got)
	}
	if err := os.WriteFile(filepath.Join(dir, ".docgen.yaml"), []byte("docs: docs\nmodule: v2 # the module\nvars:\n  a: b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := ModuleSetting(dir); got != "v2" {
		t.Errorf("module %q", got)
	}
}
