//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package cargo

import (
	"context"
	"errors"
	"os"
	"syscall"
	"time"
)

// FileLocks reports whether the lock of a target directory holds across
// processes on this system.
const FileLocks = true

// lockFile takes the flock(2) lock of f, exclusive or shared. It waits until it
// has the lock or ctx ends; flock has no wait that ctx can end, so it tries
// again at a growing interval of up to 100 ms.
func lockFile(ctx context.Context, f *os.File, exclusive bool) error {
	how := syscall.LOCK_SH | syscall.LOCK_NB
	if exclusive {
		how = syscall.LOCK_EX | syscall.LOCK_NB
	}
	wait := time.Millisecond
	for {
		err := syscall.Flock(int(f.Fd()), how)
		if err == nil {
			return nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) {
			return &os.PathError{Op: "flock", Path: f.Name(), Err: err}
		}
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return context.Cause(ctx)
		case <-t.C:
		}
		wait = min(2*wait, 100*time.Millisecond)
	}
}

// tryLockFile takes the exclusive flock(2) lock of f, or returns an error when
// another holds it.
func tryLockFile(f *os.File) error {
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if !errors.Is(err, syscall.EINTR) {
			return err
		}
	}
}

func unlockFile(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
}
