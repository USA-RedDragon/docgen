//go:build !(darwin || dragonfly || freebsd || linux || netbsd || openbsd)

package cargo

import (
	"context"
	"os"
)

// FileLocks reports whether the lock of a target directory holds across
// processes on this system. On this system, Windows among them, it holds only
// in the process: two docgen runs at once on one workspace can fail a doctest
// batch with "extern location ... does not exist" (rust-lang/cargo#2995), and
// a second run fixes it.
const FileLocks = false

func lockFile(context.Context, *os.File, bool) error { return nil }

func tryLockFile(*os.File) error { return nil }

func unlockFile(*os.File) error { return nil }
