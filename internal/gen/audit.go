package gen

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"sort"
)

// scanRepository sets g.unused and g.broken, and returns an error for each mark without its
// pair and for each repeated region name. complete is false when a selected page
// did not parse. Then the markers of that page are not known, and only the errors
// of the marks are valid. It reads each file from disk, after the render of
// pages. texts holds what update writes to each page, by key. A file that does
// not read is an error, and the rest of the scan goes on.
func (g *Generator) scanRepository(ctx context.Context, docsDir string, pages []*page, complete bool, texts map[string]string) []error {
	references := pages
	if complete && canonical(docsDir) != canonical(g.mod.Root) {
		extra, parsed := g.repositoryReferencePages(ctx)
		complete = parsed
		maps.Copy(g.regions, usedRegions(g.mod.Root, extra))
		references = append(references, extra...)
	}
	names, marks, errs := g.repositoryMarks(ctx)
	var unused []string
	for i, name := range names {
		key := canonical(filepath.Join(g.mod.Root, filepath.FromSlash(name)))
		regions, bad := pairMarks(name, marks[i])
		errs = append(errs, bad...)
		for _, m := range regions {
			if complete && !g.regions[regionKey{key, m.Name}] {
				unused = append(unused, fmt.Sprintf("%s:%d: docgen:region %s", name, m.Line, m.Name))
			}
		}
	}
	if complete {
		unused = append(unused, g.unusedVars(references)...)
		unused = append(unused, g.unusedRepos(references)...)
	}
	written, ok := writtenDiagrams(pages)
	g.scanLinks(ctx, written, texts)
	if complete && ok {
		lines, err := g.unusedDiagrams(written)
		if err != nil {
			errs = append(errs, err)
		}
		unused = append(unused, lines...)
	}
	sort.Strings(unused)
	g.unused = unused
	return errs
}

// repositoryReferencePages parses the pages outside the scanned directory, to
// read which regions, vars and repos their markers use. It runs none of their
// markers and reports none of their errors; the region scan of the repository
// reports a file that does not read. It returns false when one of those pages
// does not parse: then what that page uses is not known, so the unused results
// are skipped, as for a scanned page that does not parse.
func (g *Generator) repositoryReferencePages(ctx context.Context) ([]*page, bool) {
	read, _, _ := g.walkDocs(ctx, g.mod.Root)
	seen := make(map[string]bool, len(g.scanned))
	for _, pg := range g.scanned {
		seen[pg.key] = true
	}
	var extra []*page
	parsed := true
	for _, pg := range read {
		if ctx.Err() != nil {
			return nil, false
		}
		if seen[pg.key] || leftOut(g.roots, nil, pg) {
			continue
		}
		if pg.parse() != nil {
			parsed = false
			continue
		}
		if len(pg.markers) != 0 {
			extra = append(extra, pg)
		}
	}
	// The pages under a docgen:docgen root of an outside page belong to that
	// sample, not to this repository.
	roots := g.nestedRoots(extra, nil)
	return slices.DeleteFunc(extra, func(pg *page) bool { return leftOut(roots, nil, pg) }), parsed
}
