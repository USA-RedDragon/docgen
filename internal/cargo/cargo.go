// Package cargo finds a Cargo workspace and runs cargo for docgen.
package cargo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/USA-RedDragon/docgen/internal/gocmd"
	"github.com/USA-RedDragon/docgen/internal/proc"
)

// TargetDirName is the name of the directory of the session, in its temporary
// directory, that holds the build output of each cargo command.
const TargetDirName = "cargo-target"

// A Runner runs cargo commands. Each command builds into a target directory
// in the temporary directory of Session, never into a target directory of the
// user, and has the process group, cancellation and wait rules of proc.Run.
// Use a Runner by pointer; a copy has its own lock of the target directory.
type Runner struct {
	// Session holds the temporary directory of the run. It must not be nil.
	Session *gocmd.Session
	// Jobs is the CARGO_BUILD_JOBS value of each command. 0 leaves it to cargo.
	Jobs int
	// Acquire, when it is not nil, is called before each command of Run and
	// Exec to take one slot of the limit on concurrent commands. It returns
	// the function that releases the slot, or an error when ctx ends first.
	Acquire func(ctx context.Context) (release func(), err error)
	// Cargo is the cargo command. An empty Cargo is cargo from PATH.
	Cargo string
	// Environ is the environment each command starts from. A nil Environ is
	// the environment of the process.
	Environ []string

	// target is held shared by each command of Run and exclusively by each
	// command of RunAlone.
	target sync.RWMutex
}

func (r *Runner) cargo() string {
	if r.Cargo == "" {
		return "cargo"
	}
	return r.Cargo
}

func (r *Runner) environ() []string {
	if r.Environ == nil {
		return os.Environ()
	}
	return r.Environ
}

// ErrNotFound is the error of a missing cargo command. A marker error starts
// with the marker, so the text says what the marker needs.
var ErrNotFound = errors.New(notFoundText(runtime.GOOS))

// notFoundText returns the text of ErrNotFound on the system goos. docgen on
// js/wasm runs in the playground, which has no Rust toolchain.
func notFoundText(goos string) string {
	if goos == "js" {
		return "this marker needs cargo, and the playground has no Rust toolchain; run docgen on a computer with Rust installed for it"
	}
	return "this marker needs cargo, which is not on PATH; install a Rust toolchain from https://rustup.rs"
}

// Check returns ErrNotFound when the cargo of r is not on PATH.
func (r *Runner) Check() error {
	if _, err := exec.LookPath(r.cargo()); err != nil {
		return ErrNotFound
	}
	return nil
}

// Env returns the environment of a cargo command of the session, followed by
// extra: the environment of the process with the target directory of the
// session, no terminal color and no progress bar.
func (r *Runner) Env(extra ...string) ([]string, error) {
	tmp, err := r.Session.TempDir()
	if err != nil {
		return nil, err
	}
	base := r.environ()
	env := make([]string, 0, len(base)+4+len(extra))
	for _, e := range base {
		switch k, _, _ := strings.Cut(e, "="); k {
		case "CARGO_TARGET_DIR", "CARGO_BUILD_TARGET_DIR", "CARGO_BUILD_JOBS", "CARGO_TERM_COLOR", "CARGO_TERM_PROGRESS_WHEN":
		default:
			env = append(env, e)
		}
	}
	env = append(env, "CARGO_TARGET_DIR="+filepath.Join(tmp, TargetDirName), "CARGO_TERM_COLOR=never", "CARGO_TERM_PROGRESS_WHEN=never")
	if r.Jobs > 0 {
		env = append(env, "CARGO_BUILD_JOBS="+strconv.Itoa(r.Jobs))
	}
	return append(env, extra...), nil
}

// Run runs cargo with args in dir and returns its standard output and standard
// error. A cargo that is not on PATH gives ErrNotFound. A build command should
// pass --locked, so that it cannot change Cargo.lock; see LockedError. Commands
// of Run run at the same time as each other, but not with a command of
// RunAlone.
func (r *Runner) Run(ctx context.Context, dir string, args ...string) (string, string, error) {
	if err := r.Check(); err != nil {
		return "", "", err
	}
	return r.exec(ctx, r.target.RLock, r.target.RUnlock, dir, r.cargo(), args...)
}

// RunAlone is Run for a command that reads the target directory after cargo
// lets go of its own lock on it, such as cargo test --doc: rustdoc reads the
// libraries of the dependencies after cargo has built them and unlocked the
// build directory, so another cargo command that rebuilds one of them at that
// time makes the doctests fail with "extern location ... does not exist". No
// other command of Run or RunAlone runs while it does.
func (r *Runner) RunAlone(ctx context.Context, dir string, args ...string) (string, string, error) {
	if err := r.Check(); err != nil {
		return "", "", err
	}
	return r.exec(ctx, r.target.Lock, r.target.Unlock, dir, r.cargo(), args...)
}

// Exec runs the program name with args in dir, with the environment of Env, as
// Run runs cargo: in one slot of Acquire and with the limit
// gocmd.ExampleTimeout. Use it for a program that is not cargo, such as one
// that a cargo build made; it does not wait for a command of RunAlone. A cold
// build of a crate with many dependencies takes longer than gocmd.ToolTimeout,
// so the limit of each command is that of a run of a Go example.
func (r *Runner) Exec(ctx context.Context, dir, name string, args ...string) (string, string, error) {
	return r.exec(ctx, nil, nil, dir, name, args...)
}

// ExecCombined is Exec with one pipe for the standard output and the standard
// error, as proc.RunCombined has it.
func (r *Runner) ExecCombined(ctx context.Context, dir, name string, args ...string) (string, error) {
	out, _, err := r.do(ctx, nil, nil, func(ctx context.Context, env []string) (string, string, error) {
		out, err := proc.RunCombined(ctx, dir, env, name, args...)
		return out, "", err
	})
	return out, err
}

func (r *Runner) exec(ctx context.Context, lock, unlock func(), dir, name string, args ...string) (string, string, error) {
	return r.do(ctx, lock, unlock, func(ctx context.Context, env []string) (string, string, error) {
		return proc.Run(ctx, dir, env, name, args...)
	})
}

// do calls run in one slot of Acquire, and then, when lock is not nil, with the
// lock of the target directory that lock takes and unlock releases. The slot
// comes first: a command that holds the lock waits for nothing but its process,
// so a command that waits for the lock with a slot cannot keep a holder of the
// lock from its slot.
func (r *Runner) do(ctx context.Context, lock, unlock func(), run func(ctx context.Context, env []string) (string, string, error)) (string, string, error) {
	env, err := r.Env()
	if err != nil {
		return "", "", err
	}
	if r.Acquire != nil {
		release, err := r.Acquire(ctx)
		if err != nil {
			return "", "", err
		}
		defer release()
	}
	if lock != nil {
		lock()
		defer unlock()
		if err := context.Cause(ctx); err != nil {
			return "", "", err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, gocmd.ExampleTimeout)
	defer cancel()
	return run(ctx, env)
}

// LockedError returns err with the standard error of a cargo command, and with
// what to do when the command failed because Cargo.lock is out of date. Use it
// for a command that ran with --locked.
func LockedError(what string, err error, stderr string) error {
	stderr = strings.TrimSpace(stderr)
	if strings.Contains(stderr, "--locked") || strings.Contains(stderr, "lock file") && strings.Contains(stderr, "needs to be updated") {
		return fmt.Errorf("%s: %w\n%s\nCargo.lock is out of date and docgen does not change it; run cargo update --workspace (or cargo generate-lockfile) and commit Cargo.lock", what, err, stderr)
	}
	return fmt.Errorf("%s: %w\n%s", what, err, stderr)
}
