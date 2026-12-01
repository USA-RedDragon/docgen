// Package remote fetches the repositories of the repos setting: one commit of
// each, as a tree of files in the user cache, which later runs reuse.
package remote

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/USA-RedDragon/docgen/internal/proc"
	"github.com/goccy/go-yaml"
)

// OfflineEnv is the environment variable of the offline setting.
const OfflineEnv = "DOCGEN_OFFLINE"

// A Repo is one entry of the repos setting: the URL of a repository and the
// commit to read, as a fixed Ref (a tag or a full commit SHA) or the tip of a
// Branch. Module is the directory of the Go module and of the Cargo workspace,
// relative to the repository root, and "" means the module setting of the
// .docgen.yaml of that repository, or else the root. Web is the base URL of the
// repository on the web in the layout of GitHub, and "" means the one of a
// GitHub URL. Mount maps paths of the repository to paths of this one, for
// the links of an included page (see MountPath).
type Repo struct {
	URL    string
	Ref    string
	Branch string
	Module string
	Web    string
	Mount  map[string]string
}

var (
	fullSHA  = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)
	hexOnly  = regexp.MustCompile(`^[0-9a-fA-F]+$`)
	scpLike  = regexp.MustCompile(`^(?:[^@/]+@)?[^/:]+:`)
	urlLike  = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*://`)
	githubRe = regexp.MustCompile(`^(?:https://(?:[^@/]+@)?github\.com/|ssh://git@github\.com/|git@github\.com:)([^/]+)/([^/]+?)(?:\.git)?/?$`)
)

// IsSHA reports whether ref is a full commit SHA: 40 hex digits, or 64 for a
// repository with SHA-256 object names, in lower case.
func IsSHA(ref string) bool {
	return fullSHA.MatchString(ref)
}

// Check returns an error for an entry that does not name exactly one of a ref
// and a branch, or that has no URL, or a ref that looks like a short SHA.
func (r Repo) Check() error {
	switch {
	case r.URL == "":
		return errors.New("url is required")
	case r.Ref == "" && r.Branch == "":
		return errors.New("needs a ref: (a tag or a full commit SHA) or a branch: key")
	case r.Ref != "" && r.Branch != "":
		return errors.New("has both ref: and branch:; give one")
	case r.Ref != "" && !IsSHA(r.Ref) && hexOnly.MatchString(r.Ref) && len(r.Ref) >= 7 && len(r.Ref) < 40:
		return fmt.Errorf("ref %s looks like a short commit SHA; give the full SHA of 40 hex digits", r.Ref)
	case r.Ref != "" && IsSHA(strings.ToLower(r.Ref)) && !IsSHA(r.Ref):
		return fmt.Errorf("ref %s is a commit SHA in upper case; give it in lower case", r.Ref)
	}
	if r.Module != "" && !filepath.IsLocal(filepath.FromSlash(r.Module)) {
		return fmt.Errorf("module %s is outside the repository", r.Module)
	}
	if r.Web != "" {
		u, err := url.Parse(r.Web)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return fmt.Errorf("web %s is not an http or https URL", r.Web)
		}
	}
	return checkMount(r.Mount)
}

// WebBase returns the base URL of the repository on the web, with no slash at
// the end: Web, or the page of a GitHub URL. It returns "" when there is none.
func (r Repo) WebBase() string {
	if r.Web != "" {
		return strings.TrimRight(r.Web, "/")
	}
	if m := githubRe.FindStringSubmatch(r.URL); m != nil {
		return "https://github.com/" + m[1] + "/" + m[2]
	}
	return ""
}

// Local reports whether the URL u is a path on this computer, which git reads
// with no network: a path with no scheme and no host. A file:// URL is not
// local in this sense.
func Local(u string) bool {
	if urlLike.MatchString(u) {
		return false
	}
	if filepath.IsAbs(u) || strings.HasPrefix(u, "./") || strings.HasPrefix(u, "../") {
		return true
	}
	return !scpLike.MatchString(u)
}

// Redact returns the URL u with the password of its user info replaced, so that
// a message holds no credential.
func Redact(u string) string {
	p, err := url.Parse(u)
	if err != nil || p.User == nil {
		return u
	}
	return p.Redacted()
}

// A Checkout is the files of one commit of a repository.
type Checkout struct {
	// Dir is the directory of the files. Nothing writes to it.
	Dir string
	// SHA is the commit.
	SHA string
}

// A Fetcher fetches the repositories of a run. Each pair of URL and ref fetches
// once, also for concurrent calls. Its methods are safe for concurrent use.
type Fetcher struct {
	// CacheDir holds the checkouts, and "" means repos in the docgen directory
	// of the user cache.
	CacheDir string
	// Offline makes Fetch read the cache alone.
	Offline bool
	// Log receives the notices of a run.
	Log io.Writer
	// TempDir returns a directory that the run removes at its end, for the
	// checkouts of local paths, which take no place in the cache.
	TempDir func() (string, error)
	// Git is the git program, and "" means git on PATH.
	Git string

	mu      sync.Mutex
	fetches map[string]*fetch
}

type fetch struct {
	once sync.Once
	co   Checkout
	err  error
}

// Fetch returns the checkout of the entry r with the name name. root is the
// directory of a relative local path in its URL. An error names the repository
// and its URL, with the standard error of git.
func (f *Fetcher) Fetch(ctx context.Context, name string, r Repo, root string) (Checkout, error) {
	u := r.URL
	local := Local(u)
	if local && !filepath.IsAbs(u) {
		u = filepath.Join(root, filepath.FromSlash(u))
	}
	key := u + "\x00" + r.Ref + "\x00" + r.Branch
	f.mu.Lock()
	if f.fetches == nil {
		f.fetches = map[string]*fetch{}
	}
	ft := f.fetches[key]
	if ft == nil {
		ft = &fetch{}
		f.fetches[key] = ft
	}
	f.mu.Unlock()
	ft.once.Do(func() {
		if unsupported != "" {
			ft.err = fmt.Errorf("repo %s (%s): %s", name, Redact(r.URL), unsupported)
			return
		}
		ft.co, ft.err = f.fetch(ctx, u, local, r)
		if ft.err != nil {
			ft.err = fmt.Errorf("repo %s (%s): %w", name, Redact(r.URL), ft.err)
		}
	})
	return ft.co, ft.err
}

// cacheBase returns the directory of the checkouts of the URL u.
func (f *Fetcher) cacheBase(u string, local bool) (string, error) {
	var base string
	switch {
	case local:
		if f.TempDir == nil {
			return "", errors.New("no directory for the checkout of a local path")
		}
		dir, err := f.TempDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(dir, "repos")
	case f.CacheDir != "":
		base = f.CacheDir
	default:
		dir, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(dir, "docgen", "repos")
	}
	sum := sha256.Sum256([]byte(u))
	dir := filepath.Join(base, hex.EncodeToString(sum[:16]))
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	return dir, nil
}

func (f *Fetcher) fetch(ctx context.Context, u string, local bool, r Repo) (Checkout, error) {
	if err := r.Check(); err != nil {
		return Checkout{}, err
	}
	base, err := f.cacheBase(u, local)
	if err != nil {
		return Checkout{}, err
	}
	g := &gitRun{git: f.git(), url: u, shown: Redact(r.URL)}
	offline := f.Offline && !local
	switch {
	case IsSHA(r.Ref):
		if co, ok := cached(base, r.Ref); ok {
			return co, nil
		}
		if offline {
			return Checkout{}, fmt.Errorf("commit %s is not in the cache, and %s is set; run once with the network", r.Ref, OfflineEnv)
		}
		return g.checkout(ctx, base, r.Ref, r.Ref)
	case r.Ref != "":
		return f.tag(ctx, g, base, r.Ref, offline)
	}
	return f.branch(ctx, g, base, r.Branch, offline)
}

func (f *Fetcher) git() string {
	if f.Git != "" {
		return f.Git
	}
	return "git"
}

// tag returns the checkout of the tag name. A tag is a fixed pin, so a tag in
// the cache reads no network.
func (f *Fetcher) tag(ctx context.Context, g *gitRun, base, name string, offline bool) (Checkout, error) {
	pointer := filepath.Join(base, "tags", url.PathEscape(name))
	if sha := readPointer(pointer); sha != "" {
		if co, ok := cached(base, sha); ok {
			return co, nil
		}
	}
	if offline {
		return Checkout{}, fmt.Errorf("tag %s is not in the cache, and %s is set; run once with the network", name, OfflineEnv)
	}
	refs, err := g.lsRemote(ctx, "refs/tags/"+name)
	if err != nil {
		return Checkout{}, err
	}
	if len(refs) == 0 {
		return Checkout{}, fmt.Errorf("no tag %s; for a branch, give branch: %s instead of ref: %s", name, name, name)
	}
	co, err := g.checkout(ctx, base, "refs/tags/"+name, "")
	if err != nil {
		return Checkout{}, err
	}
	return co, writePointer(pointer, co.SHA)
}

// branch returns the checkout of the tip of the branch name. Offline, it is the
// tip of the last run that read the network, with a notice.
func (f *Fetcher) branch(ctx context.Context, g *gitRun, base, name string, offline bool) (Checkout, error) {
	pointer := filepath.Join(base, "branches", url.PathEscape(name))
	if offline {
		sha := readPointer(pointer)
		co, ok := cached(base, sha)
		if sha == "" || !ok {
			return Checkout{}, fmt.Errorf("branch %s is not in the cache, and %s is set; run once with the network", name, OfflineEnv)
		}
		if f.Log != nil {
			fmt.Fprintf(f.Log, "docgen: %s is set, so branch %s of %s is the cached tip %s\n", OfflineEnv, name, g.shown, sha)
		}
		return co, nil
	}
	refs, err := g.lsRemote(ctx, "refs/heads/"+name)
	if err != nil {
		return Checkout{}, err
	}
	sha := refs["refs/heads/"+name]
	if sha == "" {
		return Checkout{}, fmt.Errorf("no branch %s", name)
	}
	co, ok := cached(base, sha)
	if !ok {
		if co, err = g.checkout(ctx, base, sha, sha); err != nil {
			return Checkout{}, err
		}
	}
	return co, writePointer(pointer, co.SHA)
}

// cached returns the checkout of sha in base, and false when there is none.
func cached(base, sha string) (Checkout, bool) {
	if sha == "" {
		return Checkout{}, false
	}
	dir := filepath.Join(base, sha)
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return Checkout{}, false
	}
	return Checkout{Dir: dir, SHA: sha}, true
}

// readPointer returns the SHA in the file p, and "" when there is none.
func readPointer(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	sha := strings.TrimSpace(string(b))
	if !IsSHA(sha) {
		return ""
	}
	return sha
}

// writePointer writes sha to the file p through a rename, so that a concurrent
// reader reads the old or the new SHA, whole.
func writePointer(p, sha string) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".tmp-")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.WriteString(sha + "\n"); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}

// A gitRun runs the git commands of one repository. url is the URL that git
// reads, and shown is the form of the URL for messages.
type gitRun struct {
	git   string
	url   string
	shown string
}

func (g *gitRun) run(ctx context.Context, args ...string) (string, error) {
	if _, err := exec.LookPath(g.git); err != nil {
		return "", fmt.Errorf("fetching a repository needs git on PATH: %w", err)
	}
	env := append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, errOut, err := proc.Run(ctx, "", env, g.git, args...)
	if err != nil {
		if ctx.Err() != nil {
			return "", context.Cause(ctx)
		}
		msg := strings.TrimSpace(errOut)
		if g.url != g.shown {
			msg = strings.ReplaceAll(msg, g.url, g.shown)
		}
		return "", fmt.Errorf("git %s: %w\n%s", args[0], err, msg)
	}
	return out, nil
}

// lsRemote returns the SHA of each ref of the remote that matches pattern.
func (g *gitRun) lsRemote(ctx context.Context, pattern string) (map[string]string, error) {
	out, err := g.run(ctx, "ls-remote", "--", g.url, pattern)
	if err != nil {
		return nil, err
	}
	refs := map[string]string{}
	for line := range strings.Lines(out) {
		sha, ref, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if ok && ref == pattern {
			refs[ref] = sha
		}
	}
	return refs, nil
}

// checkout fetches the commit of ref into a new directory of base, with no
// history and no .git, and renames it to the SHA of the commit. want is the SHA
// that the commit must have, or "". A checkout that a concurrent run renamed
// first is the result.
func (g *gitRun) checkout(ctx context.Context, base, ref, want string) (Checkout, error) {
	tmp, err := os.MkdirTemp(base, ".fetch-")
	if err != nil {
		return Checkout{}, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	steps := [][]string{
		{"init", "--quiet", "--template=", tmp},
		{"-C", tmp, "remote", "add", "origin", g.url},
		{"-C", tmp, "fetch", "--quiet", "--depth", "1", "--filter=blob:none", "--no-tags", "origin", ref},
	}
	for _, args := range steps {
		if _, err := g.run(ctx, args...); err != nil {
			return Checkout{}, err
		}
	}
	out, err := g.run(ctx, "-C", tmp, "rev-parse", "--verify", "FETCH_HEAD^{commit}")
	if err != nil {
		return Checkout{}, err
	}
	sha := strings.TrimSpace(out)
	if want != "" && sha != want {
		return Checkout{}, fmt.Errorf("fetched commit %s, not %s", sha, want)
	}
	if _, err := g.run(ctx, "-C", tmp, "-c", "advice.detachedHead=false", "checkout", "--quiet", "--detach", sha); err != nil {
		return Checkout{}, err
	}
	if err := os.RemoveAll(filepath.Join(tmp, ".git")); err != nil {
		return Checkout{}, err
	}
	dir := filepath.Join(base, sha)
	if err := os.Rename(tmp, dir); err != nil {
		if co, ok := cached(base, sha); ok {
			return co, nil
		}
		return Checkout{}, err
	}
	return Checkout{Dir: dir, SHA: sha}, nil
}

// ModuleSetting returns the module setting of the .docgen.yaml at the root of
// the checkout dir, and "" when it has none. Its other keys do not matter.
func ModuleSetting(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, ".docgen.yaml"))
	if err != nil {
		return ""
	}
	var f struct {
		Module string `yaml:"module"`
	}
	if err := yaml.Unmarshal(b, &f); err != nil {
		return ""
	}
	return f.Module
}
