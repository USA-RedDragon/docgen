package gen

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/USA-RedDragon/docgen/internal/cargo"
	"github.com/USA-RedDragon/docgen/internal/marker"
	"github.com/USA-RedDragon/docgen/internal/rustsrc"
)

// A rustSet holds what the Rust markers of a Generator share: the runner of
// the cargo commands, the Cargo workspace in the module directory, which opens
// on first use, one build of each binary, and the syn helper, which nested runs share too. A nested run
// has its own rustSet, with its own session and module directory.
type rustSet struct {
	runner *cargo.Runner
	dir    string
	helper *rustsrc.Helper
	once   sync.Once
	ws     *cargo.Workspace
	err    error
	mu     sync.Mutex
	builds map[string]*rustBuild
	// features is the features setting.
	features cargo.Features
}

// newRustSet returns the rustSet of g, with the helper h. Each cargo command
// takes one slot of g, and the Rust work of a plan holds none of its own. With
// keep true, the cargo commands on the workspace build into its target
// directory in the cache directory of g, which later runs reuse; a workspace at
// a new path in each run, such as the copy of a nested run, keeps nothing.
func (g *Generator) newRustSet(h *rustsrc.Helper, keep bool) *rustSet {
	runner := &cargo.Runner{Session: g.session, Jobs: g.session.Jobs, Timeout: g.session.Timeout, Acquire: g.slots.acquire, Cargo: g.cargoPath, Environ: g.session.Environ}
	if keep {
		runner.Workspace = g.mod.Dir
		if dir := g.cargoDir(); dir != "" {
			runner.Workspace = dir
		}
		runner.CacheDir = g.cargoCache
		runner.Log = g.log
	}
	return &rustSet{
		runner: runner,
		dir:    g.mod.Dir,
		helper: h,
		builds: map[string]*rustBuild{},
	}
}

// cargoRunner returns the runner of the cargo commands of g.
func (g *Generator) cargoRunner() *cargo.Runner {
	return g.rust.runner
}

// cargoWorkspace returns the Cargo workspace in the module directory of g. A
// Generator reads it once, with cargo metadata, or with no cargo on PATH from
// the manifests.
func (g *Generator) cargoWorkspace(ctx context.Context) (*cargo.Workspace, error) {
	g.rust.once.Do(func() {
		fmt.Fprintln(g.log, "docgen: reading the Cargo workspace")
		g.rust.ws, g.rust.err = g.rust.runner.Open(ctx, g.rust.dir)
		if errors.Is(g.rust.err, cargo.ErrNotFound) {
			fmt.Fprintln(g.log, "docgen: cargo is not on PATH, so docgen reads the Cargo workspace from its Cargo.toml files")
			g.rust.ws, g.rust.err = cargo.ReadWorkspace(g.rust.dir)
		}
	})
	return g.rust.ws, g.rust.err
}

// cargoPackage returns the Cargo workspace of g and its package crate.
func (g *Generator) cargoPackage(ctx context.Context, crate string) (*cargo.Workspace, *cargo.Package, error) {
	ws, err := g.cargoWorkspace(ctx)
	if err != nil {
		return nil, nil, err
	}
	pkg, err := ws.Package(crate)
	if err != nil {
		return nil, nil, err
	}
	return ws, pkg, nil
}

// rustPrint returns the print= value of a Rust marker with the argument arg:
// the print setting of g when arg is "" and the setting is raw, display or
// debug. The settings go and config are for Go markers, and a Rust marker with
// no print= takes the default of Rust, a Display impl or else a Debug impl.
func (g *Generator) rustPrint(arg string) string {
	if arg != "" {
		return arg
	}
	switch g.printAs {
	case rustsrc.PrintRaw, rustsrc.PrintDisplay, rustsrc.PrintDebug:
		return g.printAs
	}
	return ""
}

// bindCrate reads crate= of a Rust marker. pkg= with it is an error.
func bindCrate(a *marker.Args) string {
	crate := a.Required(argCrate)
	if _, ok := a.Optional(argPkg); ok {
		a.Fail("has both crate= and pkg=; crate= is for Rust and pkg= is for Go")
	}
	return crate
}

// A rustValue is a value that a test on a copy of a crate prints: the value of
// a const or static, with table the configulator table of a type, or with
// config the defaults of the fields of a struct, which are rows.
type rustValue struct {
	crate   string
	name    string
	printAs string
	table   *rustsrc.Table
	config  bool
	rows    []*configRow
	feats   cargo.Features
	text    string
	err     error
}

// A rustPlan holds the Rust work of a plan: the crates to read, the values to
// print and the doctests to run, by crate. Its results are ready when prepare
// returns.
type rustPlan struct {
	crates  map[string]bool
	values  []*rustValue
	read    map[string]*rustCrate
	err     error
	batches map[string]*doctestBatch
	// symbols holds the Rust files that docgen:code symbol= reads, by path.
	symbols map[string]*rustSymbols
	// states holds the machines of docgen:states.
	states []*rustStates
}

// A rustSymbols is the result of the read of one file for docgen:code.
type rustSymbols struct {
	syms *rustsrc.Symbols
	err  error
}

// symbolFile adds the file at path to the files to read for symbol=.
func (rp *rustPlan) symbolFile(path string) {
	if rp.symbols == nil {
		rp.symbols = map[string]*rustSymbols{}
	}
	rp.symbols[path] = &rustSymbols{}
}

// symbolsOf returns the read of the file at path, or the error of the read.
func (rp *rustPlan) symbolsOf(path string) (*rustsrc.Symbols, error) {
	s := rp.symbols[path]
	if s == nil {
		return nil, fmt.Errorf("%s was not read", path)
	}
	return s.syms, s.err
}

// A rustCrate is the result of the read of one crate.
type rustCrate struct {
	pkg   *cargo.Package
	bin   string
	crate *rustsrc.Crate
	err   error
}

// docs returns the docs.rs URLs of the library that c is the read of, or nil
// when the crate has none to link to.
func (c *rustCrate) docs() *rustsrc.Docs {
	if c.bin != "" {
		return nil
	}
	return rustsrc.NewDocs(c.pkg, c.crate)
}

// rust returns the Rust plan of p, and makes it on first use.
func (p *plan) rust() *rustPlan {
	if p.rustWork == nil {
		p.rustWork = &rustPlan{crates: map[string]bool{}, batches: map[string]*doctestBatch{}}
	}
	return p.rustWork
}

// readCrate adds the crate to the crates to read.
func (rp *rustPlan) readCrate(crate string) {
	rp.crates[crate] = true
}

// value adds v to the values to print.
func (rp *rustPlan) value(v *rustValue) *rustValue {
	rp.crates[v.crate] = true
	rp.values = append(rp.values, v)
	return v
}

// crate returns the read of the crate name, or the error of the read.
func (rp *rustPlan) crate(name string) (*rustCrate, error) {
	if rp.err != nil {
		return nil, rp.err
	}
	c := rp.read[name]
	if c == nil {
		return nil, fmt.Errorf("crate %s was not read", name)
	}
	if c.err != nil {
		return nil, c.err
	}
	return c, nil
}

// lookup returns the item or module name of the crate.
func (rp *rustPlan) lookup(crate, name string) (*rustCrate, rustsrc.Found, error) {
	c, err := rp.crate(crate)
	if err != nil {
		return nil, rustsrc.Found{}, err
	}
	f, err := c.crate.Lookup(crate, name)
	return c, f, err
}

// targetOf returns the root file of the target of pkg that a marker reads: the
// library, or else the binary with the name of the package, or else its one
// binary. bin is "" for the library.
func targetOf(pkg *cargo.Package) (root, bin string, err error) {
	if lib := pkg.Lib(); lib != nil {
		return lib.Path, "", nil
	}
	var bins []cargo.Target
	for _, t := range pkg.Targets {
		if t.Kind == "bin" {
			bins = append(bins, t)
		}
	}
	for _, t := range bins {
		if t.Name == pkg.Name {
			return t.Path, t.Name, nil
		}
	}
	if len(bins) == 1 {
		return bins[0].Path, bins[0].Name, nil
	}
	return "", "", fmt.Errorf("crate %s has no library and no binary named %s", pkg.Name, pkg.Name)
}

// rustPrepare reads the crates of rp, prints its values and records its
// machines. Each cargo command takes a slot of g.
func (g *Generator) rustPrepare(ctx context.Context, rp *rustPlan) {
	rp.read = map[string]*rustCrate{}
	g.rustSymbols(ctx, rp)
	if len(rp.crates) == 0 {
		return
	}
	ws, err := g.cargoWorkspace(ctx)
	if err != nil {
		rp.err = err
		return
	}
	r := g.cargoRunner()
	var roots []string
	var names []string
	for _, name := range sortedKeys(rp.crates) {
		c := &rustCrate{}
		rp.read[name] = c
		if c.pkg, c.err = ws.Package(name); c.err != nil {
			continue
		}
		var root string
		if root, c.bin, c.err = targetOf(c.pkg); c.err != nil {
			continue
		}
		roots = append(roots, root)
		names = append(names, name)
	}
	if len(roots) == 0 {
		return
	}
	bin, err := g.rust.helper.Path(ctx, r)
	if err != nil {
		rp.err = err
		return
	}
	crates, err := rustsrc.Read(ctx, r, bin, roots)
	if err != nil {
		rp.err = err
		return
	}
	for i, name := range names {
		c := rp.read[name]
		c.crate = crates[i]
		if len(c.crate.Errors) > 0 {
			c.err = fmt.Errorf("crate %s: %s", name, strings.Join(c.crate.Errors, "; "))
		}
		for _, w := range c.crate.Warnings {
			fmt.Fprintf(g.log, "docgen: crate %s: %s\n", name, g.repoText(w))
		}
	}
	var wg sync.WaitGroup
	wg.Go(func() { g.rustValues(ctx, ws, rp) })
	g.rustStates(ctx, ws, rp, &wg)
	wg.Wait()
}

// rustSymbols reads the files of rp for docgen:code symbol= with one run of
// the helper. A file needs no crate and no Cargo workspace.
func (g *Generator) rustSymbols(ctx context.Context, rp *rustPlan) {
	if len(rp.symbols) == 0 {
		return
	}
	files := sortedKeys(rp.symbols)
	read, err := g.readSymbols(ctx, files)
	for i, f := range files {
		if err != nil {
			rp.symbols[f].err = err
			continue
		}
		rp.symbols[f].syms = read[i]
	}
}

func (g *Generator) readSymbols(ctx context.Context, files []string) ([]*rustsrc.Symbols, error) {
	abs := make([]string, len(files))
	for i, f := range files {
		var err error
		if abs[i], err = filepath.Abs(f); err != nil {
			return nil, err
		}
	}
	r := g.cargoRunner()
	bin, err := g.rust.helper.Path(ctx, r)
	if err != nil {
		return nil, err
	}
	return rustsrc.ReadSymbols(ctx, r, bin, abs)
}

// repoText returns s with each path in the repository relative to its root.
func (g *Generator) repoText(s string) string {
	for _, root := range []string{canonical(g.mod.Root), g.mod.Root} {
		s = strings.ReplaceAll(s, root+string(filepath.Separator), "")
	}
	return s
}

// rustValues prints the values of rp with one cargo test for each crate.
func (g *Generator) rustValues(ctx context.Context, ws *cargo.Workspace, rp *rustPlan) {
	targets := map[string]*rustsrc.Target{}
	ran := map[*rustValue][]*rustsrc.Request{}
	for _, v := range rp.values {
		reqs, err := rp.requests(v)
		if err != nil {
			v.err = err
			continue
		}
		flags, err := g.featureFlags(ctx, v.crate, v.feats)
		if err != nil {
			v.err = err
			continue
		}
		c := rp.read[v.crate]
		key := v.crate + "\x00" + v.feats.Key()
		t := targets[key]
		if t == nil {
			t = &rustsrc.Target{Package: v.crate, Bin: c.bin, Flags: flags}
			targets[key] = t
		}
		t.Requests = append(t.Requests, reqs...)
		ran[v] = reqs
	}
	if len(targets) == 0 {
		return
	}
	list := make([]*rustsrc.Target, 0, len(targets))
	for _, name := range sortedKeys(targets) {
		list = append(list, targets[name])
	}
	work, r, release, err := g.workspaceCopy(ws, "values")
	if err == nil {
		err = rustsrc.RunValues(ctx, r, ws.Root, work, list)
		release()
	}
	for v, reqs := range ran {
		if err != nil {
			v.err = err
			continue
		}
		for _, req := range reqs {
			if v.err == nil {
				v.err = req.Err
			}
		}
		if !v.config && len(reqs) == 1 {
			v.text = reqs[0].Text
		}
	}
}

// workspaceCopy returns an empty directory for the copy name of the workspace
// ws, the runner of the cargo commands on the copy, and the function that
// releases the directory. With a target directory of the workspace in the
// cache, the copy is at the same path in each run, so that its own target
// directory in the cache keeps the build of its dependencies (see
// cargo.LockCopy). Otherwise, or when another run holds that copy, the copy is
// in the temporary directory of the session, with its own target directory
// there, since two copies of one workspace cannot share one.
func (g *Generator) workspaceCopy(ws *cargo.Workspace, name string) (string, *cargo.Runner, func(), error) {
	ref := g.rust.runner
	r := &cargo.Runner{Session: g.session, Jobs: ref.Jobs, Timeout: ref.Timeout, Acquire: ref.Acquire, Cargo: ref.Cargo, Environ: ref.Environ}
	if ref.Workspace != "" && ref.Check() == nil {
		if dir, release, err := cargo.LockCopy(g.cargoCache, ws.Root, name); err == nil {
			r.Workspace = dir
			r.CacheDir = g.cargoCache
			r.Log = g.log
			return dir, r, release, nil
		}
	}
	work, err := g.session.WorkDir("rust-" + name + "-")
	if err != nil {
		return "", nil, nil, err
	}
	tmp, err := g.session.TempDir()
	if err != nil {
		return "", nil, nil, err
	}
	r.Workspace = work
	r.CacheDir = filepath.Join(tmp, "copy-targets")
	return work, r, func() {}, nil
}

// requests returns the test requests of v: one for a const, static or
// configulator table, and for a config struct one for each row that needs a
// run.
func (rp *rustPlan) requests(v *rustValue) ([]*rustsrc.Request, error) {
	if v.config {
		return rp.configRequests(v)
	}
	req, err := rp.request(v)
	if err != nil {
		return nil, err
	}
	return []*rustsrc.Request{req}, nil
}

// request returns the test request of v.
func (rp *rustPlan) request(v *rustValue) (*rustsrc.Request, error) {
	c, f, err := rp.lookup(v.crate, v.name)
	if err != nil {
		return nil, err
	}
	if v.table != nil {
		if err := configStruct(f, v.name, v.table); err != nil {
			return nil, err
		}
		return &rustsrc.Request{Module: f.Module, Name: f.Path, Expr: "super::" + f.Item.Name, Table: v.table, Cfg: f.Cfg()}, nil
	}
	if err := checkValueItem(f, v.name); err != nil {
		return nil, err
	}
	req := &rustsrc.Request{Module: f.Module, Name: f.Path, Expr: "super::" + f.Item.Name, Print: v.printAs, Cfg: f.Cfg()}
	if v.printAs == rustsrc.PrintName {
		req.Names = nameCandidates(c.crate, f)
	}
	return req, nil
}

// checkValueItem returns an error when f is not a const or a static that is
// not mut.
func checkValueItem(f rustsrc.Found, name string) error {
	if f.Item == nil || f.Item.Kind != rustsrc.KindConst && f.Item.Kind != rustsrc.KindStatic {
		return fmt.Errorf("%s is a %s, not a const or static", name, f.Kind())
	}
	if f.Item.Mut {
		return fmt.Errorf("%s is a static mut, which has no value to print", name)
	}
	return nil
}

// nameCandidates returns the consts of the crate other than f with the type of
// f, as written, that the module of f can name.
func nameCandidates(c *rustsrc.Crate, f rustsrc.Found) []rustsrc.Candidate {
	return constCandidates(c, f.Item.Type, f.Module, f.Item)
}

// constCandidates returns the consts of the crate other than skip with the
// type typ, as written, that the module from can name.
func constCandidates(c *rustsrc.Crate, typ string, from *rustsrc.Module, skip *rustsrc.Item) []rustsrc.Candidate {
	want := strings.Join(strings.Fields(typ), "")
	var out []rustsrc.Candidate
	for _, m := range c.Modules {
		for _, it := range m.Items {
			if it.Kind != rustsrc.KindConst || it == skip || strings.Join(strings.Fields(it.Type), "") != want {
				continue
			}
			if !visibleFrom(m, it, from) {
				continue
			}
			p := joinRust(m.Path, it.Name)
			out = append(out, rustsrc.Candidate{Expr: "crate::" + p, Name: p})
		}
	}
	slices.SortFunc(out, func(a, b rustsrc.Candidate) int { return strings.Compare(a.Name, b.Name) })
	return out
}

func joinRust(module, name string) string {
	if module == "" {
		return name
	}
	return module + "::" + name
}

// within reports whether the module from is m or a module inside it.
func within(m, from *rustsrc.Module) bool {
	return m.Path == "" || from.Path == m.Path || strings.HasPrefix(from.Path, m.Path+"::")
}

// visibleFrom reports whether code in the module from can name the item it of
// the module m: each module on the way and the item are public, or private
// in a module that holds from.
func visibleFrom(m *rustsrc.Module, it *rustsrc.Item, from *rustsrc.Module) bool {
	if it.Vis == "" && !within(m, from) {
		return false
	}
	for cur := m; cur != nil && cur.Path != ""; cur = cur.Parent() {
		if cur.Vis == "" && !within(cur.Parent(), from) {
			return false
		}
	}
	return true
}
