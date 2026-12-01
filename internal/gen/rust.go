package gen

import (
	"context"
	"fmt"
	"strings"

	"github.com/USA-RedDragon/docgen/internal/cargo"
)

// runTarget builds the example or the binary name of the package crate, runs it
// with args in the directory of the Cargo workspace, and returns its standard
// output, and its standard error. kind is example or bin. With merge, it
// returns the standard output and the standard error in one string, in the
// order that the program wrote them, and expects the exit status want.
func (g *Generator) runTarget(ctx context.Context, crate, kind, name string, args []string, feats cargo.Features, merge bool, want int) (string, string, error) {
	ws, pkg, err := g.cargoPackage(ctx, crate)
	if err != nil {
		return "", "", err
	}
	if _, err := targetName(pkg, kind, name); err != nil {
		return "", "", err
	}
	exe, err := g.cargoBuild(ctx, ws, crate, kind, name, feats)
	if err != nil {
		return "", "", err
	}
	fmt.Fprintf(g.log, "docgen: running %s %s of %s\n", kind, name, crate)
	what := fmt.Sprintf("%s %s of %s", kind, name, crate)
	if merge {
		out, err := g.rust.runner.ExecCombined(ctx, ws.Root, exe, args...)
		res := exitResult(what, want, out, err)
		return res.out, "", res.err
	}
	out, errOut, err := g.rust.runner.Exec(ctx, ws.Root, exe, args...)
	if err != nil {
		return "", "", fmt.Errorf("%s: %w\n%s", what, err, strings.TrimSpace(errOut))
	}
	return out, errOut, nil
}
