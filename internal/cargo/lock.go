package cargo

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// LockFileName is the name of the file in a target directory that docgen
// locks: shared for each command of Runner.Run, exclusive for each command of
// Runner.RunAlone.
const LockFileName = "docgen.lock"

// A targetLock is the lock of the target directory of one Runner. In the
// process, mu orders the commands. Across processes, a lock on the file
// LockFileName in the target directory does the same, where the system has one
// (FileLocks): the first shared holder of the Runner takes the shared file lock
// and the last one releases it, and an exclusive holder takes the exclusive
// file lock. Two Runners on one directory exclude each other as two processes
// do.
//
// A holder of the lock waits for nothing but its command, so a wait for the
// lock always ends.
type targetLock struct {
	mu sync.RWMutex
	// fmu guards shared and file.
	fmu    sync.Mutex
	shared int
	file   *os.File
}

// openLock opens the lock file of the target directory dir, and makes the
// directory and the file when they do not exist.
func openLock(dir string) (*os.File, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	return os.OpenFile(filepath.Join(dir, LockFileName), os.O_RDWR|os.O_CREATE, 0o600)
}

// lockedFile opens the lock file of dir and locks it.
func lockedFile(ctx context.Context, dir string, exclusive bool) (*os.File, error) {
	f, err := openLock(dir)
	if err != nil {
		return nil, err
	}
	if err := lockFile(ctx, f, exclusive); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

// rlock takes the lock of the target directory dir shared, and returns the
// function that releases it.
func (l *targetLock) rlock(ctx context.Context, dir string) (func(), error) {
	l.mu.RLock()
	l.fmu.Lock()
	defer l.fmu.Unlock()
	if l.shared == 0 {
		f, err := lockedFile(ctx, dir, false)
		if err != nil {
			l.mu.RUnlock()
			return nil, err
		}
		l.file = f
	}
	l.shared++
	return l.runlock, nil
}

func (l *targetLock) runlock() {
	l.fmu.Lock()
	l.shared--
	if l.shared == 0 {
		_ = unlockFile(l.file)
		_ = l.file.Close()
		l.file = nil
	}
	l.fmu.Unlock()
	l.mu.RUnlock()
}

// lock takes the lock of the target directory dir exclusively, and returns the
// function that releases it.
func (l *targetLock) lock(ctx context.Context, dir string) (func(), error) {
	l.mu.Lock()
	f, err := lockedFile(ctx, dir, true)
	if err != nil {
		l.mu.Unlock()
		return nil, err
	}
	return func() {
		_ = unlockFile(f)
		_ = f.Close()
		l.mu.Unlock()
	}, nil
}

// CopiesDirName is the name of the directory in the base directory of
// CacheTargetDir that holds the copies of LockCopy.
const CopiesDirName = "copies"

// LockCopy returns an empty directory for the copy name of the Cargo workspace
// at root, at the same path in each run, and the function that releases it. A
// copy at the same path keeps the target directory of CacheTargetDir from one
// run to the next, so cargo rebuilds the crates of the workspace, whose files
// the copy writes again, but not their dependencies. A copy at a new path
// gains nothing from a kept target directory, and cannot share one with
// another copy of the workspace: the build output of a crate of a workspace
// has the name of its path in the workspace, so a copy whose files are older
// than a build of another copy runs the code of the other copy.
//
// The lock is exclusive, across processes, and LockCopy does not wait for it:
// when another run holds it, when the system has no file locks (FileLocks), or
// when base is not writable, LockCopy returns an error, and the caller makes a
// copy in its own temporary directory instead. A base of "" is the one of
// CacheTargetDir.
func LockCopy(base, root, name string) (string, func(), error) {
	if !FileLocks {
		return "", nil, errors.New("no file locks on this system")
	}
	base, err := cacheBase(base)
	if err != nil {
		return "", nil, err
	}
	key, err := pathKey(root)
	if err != nil {
		return "", nil, err
	}
	slot := filepath.Join(base, CopiesDirName, key, name)
	f, err := openLock(slot)
	if err != nil {
		return "", nil, err
	}
	if err := tryLockFile(f); err != nil {
		_ = f.Close()
		return "", nil, err
	}
	release := func() {
		_ = unlockFile(f)
		_ = f.Close()
	}
	dir := filepath.Join(slot, "workspace")
	if err := os.RemoveAll(dir); err != nil {
		release()
		return "", nil, err
	}
	if err := os.Mkdir(dir, 0o750); err != nil {
		release()
		return "", nil, err
	}
	return dir, release, nil
}
