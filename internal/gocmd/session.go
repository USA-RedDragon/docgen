package gocmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/USA-RedDragon/docgen/internal/proc"
)

// A Session holds the temporary directory of one docgen run, in the user cache.
// The directory is the GOTMPDIR of each go command of the session, so that the
// build directory of an interrupted go command is where Close removes it, and
// builds are not on a tmpfs. Env and WorkDir make the directory on first use, so
// with no go command there is no change in the cache. Jobs is the -p value of the
// go commands, and 0 adds no -p. Tags holds the build tags of the go commands.
// Environ and CacheDir replace the environment and the user cache of the process.
// The zero value is ready to use. The methods are safe for concurrent use, other
// than SetWorkspace, which comes before the first command.
type Session struct {
	// Go is the go command, and "" means go on PATH.
	Go   string
	Jobs int
	Tags []string
	// Timeout is the timeout setting: the limit of a run of an example, of a
	// program and of the tests of a package. The limits of a tool and of a
	// recording are ToolLimit and RecordLimit of it. 0 sets no limit.
	Timeout time.Duration
	// Environ is the environment of the go commands, and nil means os.Environ().
	Environ []string
	// CacheDir holds the docgen directory of the session, and "" means the
	// user cache.
	CacheDir  string
	mu        sync.Mutex
	dir       string
	parent    *Session
	workspace *string
	savedOnce sync.Once
	saved     string
	savedErr  error
}

// Nested returns a session with the settings of s. Its temporary directory is
// in the one of s, and it reads the saved GOFLAGS of s.
func (s *Session) Nested() *Session {
	return &Session{Go: s.Go, Jobs: s.Jobs, Tags: s.Tags, Timeout: s.Timeout, Environ: s.Environ, CacheDir: s.CacheDir, parent: s}
}

// WithLimit returns ctx with the limit of the timeout setting, for a run of an
// example, of a program or of the tests of a package.
func (s *Session) WithLimit(ctx context.Context) (context.Context, context.CancelFunc) {
	return proc.WithLimit(ctx, s.Timeout)
}

// WithToolLimit is WithLimit with the limit of ToolLimit, for a build or a run
// of a tool.
func (s *Session) WithToolLimit(ctx context.Context) (context.Context, context.CancelFunc) {
	return proc.WithLimit(ctx, ToolLimit(s.Timeout))
}

// WithRecordLimit is WithLimit with the limit of RecordLimit, for a run of the
// tests of a package with the state hook.
func (s *Session) WithRecordLimit(ctx context.Context) (context.Context, context.CancelFunc) {
	return proc.WithLimit(ctx, RecordLimit(s.Timeout))
}

// SetWorkspace sets the GOWORK value of the go commands of the session.
func (s *Session) SetWorkspace(value string) {
	s.workspace = &value
}

// Workspace returns the GOWORK value of the go commands of the session: the value
// of SetWorkspace in the session or a parent, or else the value of the process.
func (s *Session) Workspace() string {
	for p := s; p != nil; p = p.parent {
		if p.workspace != nil {
			return *p.workspace
		}
	}
	return lookup(s.environment(), "GOWORK")
}

// environment returns the environment of the go commands of the session.
func (s *Session) environment() []string {
	if s.Environ == nil {
		return os.Environ()
	}
	return s.Environ
}

func (s *Session) tempDir() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dir != "" {
		return s.dir, nil
	}
	base, err := s.baseDir()
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(base, "run-")
	if err != nil {
		return "", err
	}
	if s.dir, err = filepath.Abs(dir); err != nil {
		return "", err
	}
	return s.dir, nil
}

// baseDir returns the directory that holds the temporary directory of the
// session: the one of the parent session, or else docgen in the user cache.
func (s *Session) baseDir() (string, error) {
	if s.parent != nil {
		return s.parent.tempDir()
	}
	base := s.CacheDir
	if base == "" {
		var err error
		if base, err = os.UserCacheDir(); err != nil {
			base = os.TempDir()
		}
	}
	base = filepath.Join(base, "docgen")
	if err := os.MkdirAll(base, 0o750); err != nil {
		return "", err
	}
	return base, nil
}

// TempDir returns the temporary directory of the session.
func (s *Session) TempDir() (string, error) {
	return s.tempDir()
}

// savedGoflags returns the GOFLAGS value of go env -w. The session reads it once.
// A GOFLAGS variable of a go command replaces that value, so the session adds it
// to the variable that it sets.
func (s *Session) savedGoflags(ctx context.Context) (string, error) {
	if s.parent != nil {
		return s.parent.savedGoflags(ctx)
	}
	s.savedOnce.Do(func() {
		dir, err := s.tempDir()
		if err != nil {
			s.savedErr = err
			return
		}
		ctx, cancel := s.WithToolLimit(ctx)
		defer cancel()
		out, errOut, err := s.RunEnv(ctx, dir, s.environment(), "env", "GOFLAGS")
		if err != nil {
			s.savedErr = fmt.Errorf("go env GOFLAGS: %w\n%s", err, errOut)
			return
		}
		s.saved = strings.TrimSpace(out)
	})
	return s.saved, s.savedErr
}

// Env returns the environment of a go command of the session,
// followed by extra.
func (s *Session) Env(ctx context.Context, extra ...string) ([]string, error) {
	dir, err := s.tempDir()
	if err != nil {
		return nil, err
	}
	flags := lookup(s.environment(), "GOFLAGS")
	if flags == "" && (s.Jobs > 0 || len(s.Tags) > 0) {
		if flags, err = s.savedGoflags(ctx); err != nil {
			return nil, err
		}
	}
	return flagsEnv(s.environment(), flags, s.Jobs, s.Tags, append([]string{"GOTMPDIR=" + dir, "GOWORK=" + s.Workspace()}, extra...)...), nil
}

// BuildTags returns the build tags of the go commands: those of a -tags in
// GOFLAGS, or else in the saved GOFLAGS, then Tags.
func (s *Session) BuildTags(ctx context.Context) []string {
	flags := lookup(s.environment(), "GOFLAGS")
	if flags == "" {
		flags, _ = s.savedGoflags(ctx)
	}
	return append(goflagsTags(flags), s.Tags...)
}

// WorkDir makes a directory in the temporary directory of the session. The
// name of the directory starts with prefix.
func (s *Session) WorkDir(prefix string) (string, error) {
	dir, err := s.tempDir()
	if err != nil {
		return "", err
	}
	return os.MkdirTemp(dir, prefix)
}

// Run runs go with args in dir, as the package function Run does, with the
// environment of Env.
func (s *Session) Run(ctx context.Context, dir string, args ...string) (string, string, error) {
	env, err := s.Env(ctx)
	if err != nil {
		return "", "", err
	}
	return s.RunEnv(ctx, dir, env, args...)
}

// Command returns the go command of the session.
func (s *Session) Command() string {
	if s.Go == "" {
		return "go"
	}
	return s.Go
}

// Found reports whether the go command of the session exists.
func (s *Session) Found() bool {
	_, err := exec.LookPath(s.Command())
	return err == nil
}

// RunEnv runs the go command of the session with args in dir and the
// environment env, as the package function Run does.
func (s *Session) RunEnv(ctx context.Context, dir string, env []string, args ...string) (string, string, error) {
	return RunCommand(ctx, s.Command(), dir, env, args...)
}

// Close removes the temporary directory of the session and all that it holds.
// The next use makes a new one.
func (s *Session) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := s.dir
	s.dir = ""
	if dir == "" {
		return nil
	}
	return os.RemoveAll(dir)
}
