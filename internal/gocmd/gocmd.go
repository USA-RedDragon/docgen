// Package gocmd runs the go command.
package gocmd

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/USA-RedDragon/docgen/internal/proc"
)

// The limits of one go command or built program.
const (
	// ToolTimeout limits a build or a run of a tool.
	ToolTimeout = 5 * time.Minute
	// ExampleTimeout limits a run of an example or of the Examples of a package.
	ExampleTimeout = 10 * time.Minute
	// RecordTimeout limits a run of the tests of a package with the state hook.
	RecordTimeout = 20 * time.Minute
	// WaitDelay limits the wait for a process after its context ends.
	WaitDelay = proc.WaitDelay
)

// lookup returns the last value of key in env, which holds KEY=value entries,
// as exec.Cmd.Env does.
func lookup(env []string, key string) string {
	for i := len(env) - 1; i >= 0; i-- {
		if v, ok := strings.CutPrefix(env[i], key+"="); ok {
			return v
		}
	}
	return ""
}

// goEnv returns env with the jobs and tags of a run added to its GOFLAGS, as
// flagsEnv does.
func goEnv(env []string, jobs int, tags []string, extra ...string) []string {
	return flagsEnv(env, lookup(env, "GOFLAGS"), jobs, tags, extra...)
}

// flagsEnv returns env with GOFLAGS set to flags and
// the jobs and tags of a run, and with no GOTMPDIR, followed by extra. jobs 0
// adds no -p. The tags join a -tags of flags, because the last -tags replaces the
// ones before it. The rest of env does not change, so GOPROXY and
// GOWORK have the same effect as for any go command.
func flagsEnv(environ []string, flags string, jobs int, tags []string, extra ...string) []string {
	add := func(flag string) {
		flags = strings.TrimSpace(flags + " " + flag)
	}
	if jobs > 0 {
		add("-p=" + strconv.Itoa(jobs))
	}
	if len(tags) > 0 {
		add("-tags=" + strings.Join(append(goflagsTags(flags), tags...), ","))
	}
	env := []string{}
	for _, e := range environ {
		k, _, _ := strings.Cut(e, "=")
		if k != "GOFLAGS" && k != "GOTMPDIR" {
			env = append(env, e)
		}
	}
	env = append(env, "GOFLAGS="+flags)
	return append(env, extra...)
}

// goflagsFields splits a GOFLAGS value as the go command does: at white space,
// with quotes around a field that holds some.
func goflagsFields(s string) []string {
	const space = " \t\r\n"
	var fields []string
	for {
		s = strings.TrimLeft(s, space)
		if s == "" {
			return fields
		}
		if q := s[0]; q == '"' || q == '\'' {
			if end := strings.IndexByte(s[1:], q); end >= 0 {
				fields = append(fields, s[1:end+1])
				s = s[end+2:]
				continue
			}
		}
		end := strings.IndexAny(s, space)
		if end < 0 {
			end = len(s)
		}
		fields = append(fields, s[:end])
		s = s[end:]
	}
}

// goflagsTags returns the build tags of the last -tags of the GOFLAGS value s.
func goflagsTags(s string) []string {
	var tags []string
	for _, f := range goflagsFields(s) {
		v, ok := strings.CutPrefix(strings.TrimPrefix(f, "-"), "-tags=")
		if !ok {
			v, ok = strings.CutPrefix(f, "-tags=")
		}
		if ok {
			tags = strings.FieldsFunc(v, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
		}
	}
	return tags
}

// Run runs go with args in dir and returns its standard output and standard
// error. The process rules are those of proc.Run.
func Run(ctx context.Context, dir string, env []string, args ...string) (string, string, error) {
	return RunCommand(ctx, "go", dir, env, args...)
}

// RunCommand is Run with the go command name, which is looked up on PATH unless
// it holds a path separator.
func RunCommand(ctx context.Context, name, dir string, env []string, args ...string) (string, string, error) {
	return proc.Run(ctx, dir, env, name, args...)
}

// RunGroup runs cmd in a process group of its own, with the rules of proc.Run.
// cmd comes from exec.CommandContext with ctx.
func RunGroup(ctx context.Context, cmd *exec.Cmd) error {
	return proc.RunGroup(ctx, cmd)
}
