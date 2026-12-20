package gen

import (
	"context"
	"fmt"
	"maps"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/USA-RedDragon/docgen/internal/gomod"
	"github.com/USA-RedDragon/docgen/internal/marker"
	"github.com/USA-RedDragon/docgen/internal/remote"
)

const argRepo = "repo"

// A repoHandler is a marker of a kind that reads files, with an optional repo=:
// the name of an entry of the repos setting. With it, the marker reads the
// files of that repository at its ref, with the rules of the kind.
type repoHandler struct {
	handler
	repo string
	err  error
	run  *repoRun
}

func (h *repoHandler) Bind(a *marker.Args) {
	h.repo, _ = a.Shared(argRepo)
	a.NonEmpty(argRepo)
	h.handler.Bind(a)
}

func (h *repoHandler) plan(p *plan) {
	if h.repo == "" {
		h.handler.plan(p)
		return
	}
	h.run, h.err = p.repoRun(h.repo)
	if h.err == nil {
		h.run.handlers = append(h.run.handlers, h.handler)
	}
}

func (h *repoHandler) fill(ctx context.Context, j job) (string, []outFile, error) {
	if h.repo == "" {
		return h.handler.fill(ctx, j)
	}
	if h.err != nil {
		return "", nil, h.err
	}
	if h.run.err != nil {
		return "", nil, h.run.err
	}
	j.Generator, j.prepared = h.run.gen, h.run.res
	return h.handler.fill(ctx, j)
}

// localHandler returns the handler of a marker with no repo=, and false for a
// marker that reads another repository.
func localHandler(h handler) (handler, bool) {
	if r, ok := h.(*repoHandler); ok {
		return r.handler, r.repo == ""
	}
	return h, true
}

// A noRepoHandler is a marker of a kind that reads no file, for which repo= is
// an error.
type noRepoHandler struct {
	handler
	why string
}

func (h *noRepoHandler) Bind(a *marker.Args) {
	if _, ok := a.Optional(argRepo); ok {
		a.Fail("takes no repo=: " + h.why)
	}
	h.handler.Bind(a)
}

// A repoRun is the work of the markers of a plan that read one entry of the
// repos setting: a Generator for the checkout of that entry, and the result of
// its plan.
type repoRun struct {
	name     string
	repo     remote.Repo
	handlers []handler
	gen      *Generator
	res      *prepared
	co       remote.Checkout
	err      error
}

// repoRun returns the run of the entry name of the repos setting, and adds it to
// the plan when it is new. An unknown name is an error that lists the names.
func (p *plan) repoRun(name string) (*repoRun, error) {
	if r := p.repos[name]; r != nil {
		return r, nil
	}
	repo, ok := p.gen.repos[name]
	if !ok {
		if len(p.gen.repos) == 0 {
			return nil, fmt.Errorf("no repo %s; the repos setting of %s has no entry", name, p.gen.varsFile)
		}
		return nil, fmt.Errorf("no repo %s in the repos setting of %s; the names are %s", name, p.gen.varsFile, strings.Join(slices.Sorted(maps.Keys(p.gen.repos)), ", "))
	}
	r := &repoRun{name: name, repo: repo}
	p.repos[name] = r
	return r, nil
}

// remoteRun fetches the checkout of r, then plans and prepares the work of its
// markers in a Generator for that checkout, in the pool w.
func (g *Generator) remoteRun(ctx context.Context, w *pool, r *repoRun) {
	r.co, r.err = g.fetcher.Fetch(ctx, r.name, r.repo, g.mod.Root)
	if r.err != nil {
		return
	}
	module := r.repo.Module
	if module == "" {
		module = remote.ModuleSetting(r.co.Dir)
	}
	if module == "" {
		module = "."
	}
	if !localTo(r.co.Dir, filepath.ToSlash(module)) {
		r.err = fmt.Errorf("repo %s: module %s is outside the repository", r.name, module)
		return
	}
	inner, err := New(r.co.Dir, filepath.Join(r.co.Dir, filepath.FromSlash(module)), g.log, Options{
		Jobs:     g.session.Jobs,
		Timeout:  g.session.Timeout,
		Tags:     g.session.Tags,
		Settings: g.settings,
		Print:    g.printAs,
		Depth:    g.depth,
		VarsFile: g.varsFile,
	})
	if err != nil {
		r.err = fmt.Errorf("repo %s: %w", r.name, err)
		return
	}
	inner.mod.Hint = "module: of repo " + r.name + " in " + g.varsFile
	inner.session = g.session.Nested()
	workspace := ""
	if g.session.Workspace() == workspaceOff {
		workspace = workspaceOff
	}
	inner.session.SetWorkspace(workspace)
	inner.slots = g.slots
	inner.cargoCache = g.cargoCache
	inner.cargoPath = g.cargoPath
	inner.rust = inner.newRustSet(g.rust.helper, !remote.Local(r.repo.URL))
	inner.rust.features = g.rust.features
	inner.level = g.level
	inner.fetcher = g.fetcher
	inner.offline = g.offline
	inner.origin = &origin{name: r.name, web: r.repo.WebBase(), sha: r.co.SHA, repo: r.repo, root: g.mod.Root}
	r.gen = inner
	p := inner.newPlan()
	for _, h := range r.handlers {
		h.plan(p)
	}
	w.withoutSlot(func() { r.res, r.err = inner.prepare(ctx, p) })
}

// An origin is the repository of a Generator for a checkout: the name of its
// entry, the base URL of the repository on the web, the commit, the entry
// itself, and the root of the repository whose pages read the checkout.
type origin struct {
	name string
	web  string
	sha  string
	repo remote.Repo
	root string
}

// unusedRepos returns a line for each entry of the repos setting that no marker
// of pages reads.
func (g *Generator) unusedRepos(pages []*page) []string {
	used := map[string]bool{}
	for _, pg := range pages {
		for _, m := range pg.markers {
			if h, ok := m.handler.(*repoHandler); ok && h.repo != "" {
				used[h.repo] = true
			}
		}
	}
	var lines []string
	for _, name := range sortedKeys(g.repos) {
		if !used[name] {
			lines = append(lines, g.varsFile+": repo "+name)
		}
	}
	return lines
}

// A remoteTree is the checkout of a repository that the links of the pages can
// point into, by its URLs on the web.
type remoteTree struct {
	prefixes []string
	dir      string
}

// remoteTrees returns the checkouts of the repos of the plan p that have a base
// URL on the web.
func remoteTrees(p *plan) []remoteTree {
	var trees []remoteTree
	for _, name := range sortedKeys(p.repos) {
		r := p.repos[name]
		web := r.repo.WebBase()
		if r.err != nil || r.co.Dir == "" || web == "" {
			continue
		}
		prefixes := make([]string, 0, 3)
		for _, kind := range []string{"blob", "tree", "raw"} {
			prefixes = append(prefixes, web+"/"+kind+"/"+r.co.SHA+"/")
		}
		trees = append(trees, remoteTree{prefixes: prefixes, dir: r.co.Dir})
	}
	return trees
}

// remoteFile returns the path in a checkout of the run of the URL target, with
// no query and no fragment, and false when target is not a URL of a file at the
// commit of a checkout.
func (g *Generator) remoteFile(target string) (string, bool) {
	target, _, _ = strings.Cut(target, "#")
	target, _, _ = strings.Cut(target, "?")
	for _, t := range g.trees {
		for _, prefix := range t.prefixes {
			rest, ok := strings.CutPrefix(target, prefix)
			if !ok {
				continue
			}
			rel := filepath.FromSlash(decodePath(strings.TrimSuffix(rest, "/")))
			if rest == "" {
				return t.dir, true
			}
			full := filepath.Join(t.dir, rel)
			if !filepath.IsLocal(rel) || !gomod.Inside(t.dir, full) {
				return "", true
			}
			return full, true
		}
	}
	return "", false
}

// decodePath returns the path s of a URL with its escapes resolved, or s when
// it holds a bad escape.
func decodePath(s string) string {
	if d, err := url.PathUnescape(s); err == nil {
		return d
	}
	return s
}
