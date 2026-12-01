package gen

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/USA-RedDragon/docgen/internal/gocmd"
	"github.com/USA-RedDragon/docgen/internal/gomod"
	"github.com/USA-RedDragon/docgen/internal/proc"
)

// A programRun names one run of a Go program or a shell command.
type programRun struct {
	cmd     string
	command string
	merge   bool
	exit    int
}

func (r programRun) String() string {
	name := r.command
	if r.cmd != "" {
		name = r.cmd
	}
	if r.merge {
		return fmt.Sprintf("%s (exit %d)", name, r.exit)
	}
	return name
}

// A programResult is the output of one run.
type programResult struct {
	out    string
	errOut string
	err    error
}

// runProgram runs the Go program or the shell command of r.
func (g *Generator) runProgram(ctx context.Context, r programRun) programResult {
	fmt.Fprintf(g.log, "docgen: running %s\n", r)
	runCtx, cancel := context.WithTimeout(ctx, gocmd.ExampleTimeout)
	defer cancel()
	if r.cmd != "" {
		return g.runGo(runCtx, r.cmd, r.merge, r.exit)
	}
	return g.runShell(runCtx, r.command, r.merge, r.exit)
}

// runGo runs the Go program in the directory cmd of the repository, from its
// nearest go.mod.
func (g *Generator) runGo(ctx context.Context, cmd string, merge bool, want int) programResult {
	dir := g.mod.RootDir(cmd)
	if !gomod.HasGo(dir) {
		return programResult{err: fmt.Errorf("no Go command in %s", cmd)}
	}
	mod, err := gomod.ModuleRoot(dir)
	if err != nil {
		return programResult{err: fmt.Errorf("%s: %w", cmd, err)}
	}
	rel, err := filepath.Rel(mod, dir)
	if err != nil {
		return programResult{err: err}
	}
	pkg := "./" + filepath.ToSlash(rel)
	if merge {
		return g.runBuilt(ctx, cmd, mod, pkg, want)
	}
	out, errOut, err := g.session.Run(ctx, mod, "run", pkg)
	if err != nil {
		err = fmt.Errorf("go run %s: %w\n%s", cmd, err, errOut)
	}
	return programResult{out: out, errOut: errOut, err: err}
}

// runBuilt builds the package pkg of the module at mod, runs it with its
// standard output and standard error in one pipe, and expects the exit status
// want. go run has no exit status of the program to give, so the program runs
// on its own.
func (g *Generator) runBuilt(ctx context.Context, cmd, mod, pkg string, want int) programResult {
	work, err := g.session.WorkDir("output-")
	if err != nil {
		return programResult{err: err}
	}
	defer func() { _ = os.RemoveAll(work) }()
	bin, _, err := g.buildCommand(ctx, mod, pkg, work)
	if err != nil {
		return programResult{err: fmt.Errorf("go build %s: %w", cmd, err)}
	}
	env, err := g.session.Env(ctx)
	if err != nil {
		return programResult{err: err}
	}
	out, err := proc.RunCombined(ctx, mod, env, bin)
	return exitResult(cmd, want, out, err)
}

// exitResult returns the result of a program that wrote out to one pipe and
// ended with err, when the expected exit status is want.
func exitResult(what string, want int, out string, err error) programResult {
	got := 0
	if err != nil {
		var ok bool
		if got, ok = proc.ExitCode(err); !ok {
			return programResult{err: fmt.Errorf("%s: %w\n%s", what, err, strings.TrimRight(out, "\n"))}
		}
	}
	if got != want {
		return programResult{err: exitError(want, got, out)}
	}
	return programResult{out: out}
}

// runShell runs command with sh in the repository root.
func (g *Generator) runShell(ctx context.Context, command string, merge bool, want int) programResult {
	env, err := g.session.Env(ctx)
	if err != nil {
		return programResult{err: err}
	}
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = g.mod.Root
	cmd.Env = env
	var out, errOut strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if merge {
		cmd.Stderr = &out
	}
	err = gocmd.RunGroup(ctx, cmd)
	if merge {
		return exitResult(command, want, out.String(), err)
	}
	if err != nil {
		return programResult{err: fmt.Errorf("%s: %w\n%s", command, err, errOut.String())}
	}
	return programResult{out: out.String(), errOut: errOut.String()}
}

// runTest runs the Examples with the names in tests of the package ip and
// returns the error of the run.
func (g *Generator) runTest(ctx context.Context, ip string, tests map[string]bool) error {
	names := make([]string, 0, len(tests))
	for _, n := range sortedKeys(tests) {
		names = append(names, regexp.QuoteMeta("Example"+n))
	}
	fmt.Fprintf(g.log, "docgen: running %d examples of %s\n", len(names), g.mod.ShortPath(ip))
	runCtx, cancel := context.WithTimeout(ctx, gocmd.ExampleTimeout)
	defer cancel()
	out, errOut, err := g.session.Run(runCtx, g.mod.Dir, "test", "-count=1", "-run", "^("+strings.Join(names, "|")+")$", ip)
	if err != nil {
		return fmt.Errorf("go test %s: %w\n%s%s", g.mod.ShortPath(ip), err, out, errOut)
	}
	return nil
}
