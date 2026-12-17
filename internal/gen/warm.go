package gen

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/USA-RedDragon/docgen/internal/cargo"
	"github.com/USA-RedDragon/docgen/internal/gocmd"
)

// warmCaches downloads the Go modules and the Cargo crates of the repository
// of g, so that a shell command of an exec= marker runs with the caches full:
// go prints a "go: downloading" line on its standard error for each module
// that it fetches, and exit= shows that stream. A download that fails is a
// warning, since the command may need no module, and a command that does
// fails with its own error.
func (g *Generator) warmCaches(ctx context.Context) {
	label := g.warmLabel()
	if g.mod.Path != "" {
		fmt.Fprintf(g.log, "docgen: downloading the Go modules of %s\n", label)
		g.warm(ctx, "go mod download", func(ctx context.Context) (string, error) {
			release, err := g.slots.acquire(ctx)
			if err != nil {
				return "", err
			}
			defer release()
			ctx, cancel := context.WithTimeout(ctx, gocmd.ExampleTimeout)
			defer cancel()
			_, errOut, err := g.session.Run(ctx, g.mod.Dir, "mod", "download")
			return errOut, err
		})
	}
	dir := g.cargoDir()
	if dir == "" || g.cargoRunner().Check() != nil {
		return
	}
	fmt.Fprintf(g.log, "docgen: downloading the Cargo crates of %s\n", label)
	g.warm(ctx, "cargo fetch --locked", func(ctx context.Context) (string, error) {
		_, errOut, err := g.cargoRunner().Run(ctx, dir, "fetch", "--locked")
		return errOut, err
	})
}

// warm runs fn in a slot and writes a warning with the command name and the
// standard error when it fails. A run that ends with ctx is not a warning.
func (g *Generator) warm(ctx context.Context, name string, fn func(ctx context.Context) (string, error)) {
	errOut, err := fn(ctx)
	if err != nil && ctx.Err() == nil && !errors.Is(err, cargo.ErrNotFound) {
		fmt.Fprintf(g.log, "docgen: warning: %s in %s failed, so exec= commands may download what they need: %v\n%s\n", name, g.warmLabel(), err, strings.TrimSpace(errOut))
	}
}

// warmLabel names the repository of g in the progress lines of the warm-up.
func (g *Generator) warmLabel() string {
	if g.origin != nil {
		return "repo " + g.origin.name
	}
	return g.repoRel(g.mod.Dir)
}

// cargoDir returns the directory of g that holds a Cargo.toml, the module
// directory or else the repository root, and "" when neither does.
func (g *Generator) cargoDir() string {
	for _, dir := range []string{g.mod.Dir, g.mod.Root} {
		if _, err := os.Stat(filepath.Join(dir, "Cargo.toml")); err == nil {
			return dir
		}
	}
	return ""
}
