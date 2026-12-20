// Package proc runs a tool such as go or cargo in a process group of its own.
package proc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

// WaitDelay limits the wait for a process after its context ends.
const WaitDelay = 5 * time.Second

// A LimitError is the error of a command that the end of a limit from
// WithLimit stopped. It reads as the cause of the stop, so that a command that a
// user interrupt stopped does not.
type LimitError struct {
	// Limit is the duration that ended.
	Limit time.Duration
}

func (e *LimitError) Error() string {
	return fmt.Sprintf("stopped after the %s timeout; raise timeout in .docgen.yaml or with -timeout (0 for no limit)", e.Limit)
}

// Unwrap returns context.DeadlineExceeded.
func (e *LimitError) Unwrap() error { return context.DeadlineExceeded }

// WithLimit returns a context that ends after limit, with a *LimitError as its
// cause. A limit of 0 or less sets none. RunGroup, and so Run and RunCombined,
// return the *LimitError for a command that the limit stopped.
func WithLimit(ctx context.Context, limit time.Duration) (context.Context, context.CancelFunc) {
	if limit <= 0 {
		return context.WithCancel(ctx)
	}
	return context.WithTimeoutCause(ctx, limit, &LimitError{Limit: limit})
}

// Run runs the tool name with args in dir and returns its standard output and
// standard error. When ctx ends, Run sends an interrupt to the process group of
// the tool, and kills a process that is alive after WaitDelay. When the output
// stays open after the tool exits, Run returns after at most WaitDelay with no
// error.
func Run(ctx context.Context, dir string, env []string, name string, args ...string) (string, string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = env
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := RunGroup(ctx, cmd)
	return out.String(), errb.String(), err
}

// RunCombined is Run with one pipe for the standard output and the standard
// error, so that the result holds both in the order that the tool wrote them.
func RunCombined(ctx context.Context, dir string, env []string, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = env
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := RunGroup(ctx, cmd)
	return out.String(), err
}

// ExitCode returns the exit status of the process that err reports, and false
// when err is not the exit of a process, such as a process that a signal ended.
func ExitCode(err error) (int, bool) {
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.Exited() {
		return ee.ExitCode(), true
	}
	return 0, false
}

// RunGroup runs cmd in a process group of its own, with the rules of Run. cmd
// comes from exec.CommandContext with ctx.
func RunGroup(ctx context.Context, cmd *exec.Cmd) error {
	cmd.WaitDelay = WaitDelay
	isolate(cmd)
	err := cmd.Run()
	if ctx.Err() != nil {
		killGroup(cmd)
		var limit *LimitError
		if err != nil && errors.As(context.Cause(ctx), &limit) {
			err = limit
		}
	} else if errors.Is(err, exec.ErrWaitDelay) {
		err = nil
	}
	return err
}
