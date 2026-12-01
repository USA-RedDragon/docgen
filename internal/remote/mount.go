package remote

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

// checkMount returns an error for the first entry of mount, in key order, that
// is not valid: a key or a value that is not a clean relative path, a directory
// that maps to a file or a file to a directory, and two keys of one path.
func checkMount(mount map[string]string) error {
	byPath := map[string]string{}
	for _, key := range slices.Sorted(maps.Keys(mount)) {
		value := mount[key]
		if err := mountPath(key); err != nil {
			return fmt.Errorf("mount: key %q %w", key, err)
		}
		if err := mountPath(value); err != nil {
			return fmt.Errorf("mount: %s: value %q %w", key, value, err)
		}
		switch dir := strings.HasSuffix(key, "/"); {
		case dir && !strings.HasSuffix(value, "/"):
			return fmt.Errorf("mount: %s is a directory, so its value %s must end in /", key, value)
		case !dir && strings.HasSuffix(value, "/"):
			return fmt.Errorf("mount: %s is a file, so its value %s must not end in /", key, value)
		}
		p := strings.TrimSuffix(key, "/")
		if other, ok := byPath[p]; ok {
			return fmt.Errorf("mount: keys %s and %s name one path; give one", other, key)
		}
		byPath[p] = key
	}
	return nil
}

// mountPath returns an error for a key or a value of the mount setting that is
// not a clean path in a repository: a directory with a / at its end, or a file.
func mountPath(p string) error {
	trimmed := strings.TrimSuffix(p, "/")
	switch {
	case p == "":
		return errors.New("is empty")
	case strings.Contains(p, `\`):
		return errors.New("holds a \\; separate the parts of a path with /")
	case strings.HasPrefix(p, "/"):
		return errors.New("is absolute; give a path relative to the repository root")
	case trimmed == "" || trimmed == ".":
		return errors.New("is the repository root; give a directory or a file in it")
	case trimmed == ".." || strings.HasPrefix(trimmed, "../") || strings.Contains(trimmed, "/../") || strings.HasSuffix(trimmed, "/.."):
		return errors.New("leaves the repository")
	case path.Clean(trimmed) != trimmed:
		return fmt.Errorf("is not a clean path; give %s", path.Clean(trimmed)+p[len(trimmed):])
	}
	return nil
}

// MountPath returns the path in this repository of rel, a clean slash path in
// the repository of r, by the longest key of Mount that holds it: a directory
// key holds the paths below it and the directory itself, and a file key holds
// that file. It returns false when no key holds rel.
func (r Repo) MountPath(rel string) (string, bool) {
	best := ""
	for key := range r.Mount {
		dir, ok := strings.CutSuffix(key, "/")
		if rel == key || rel == dir || ok && strings.HasPrefix(rel, key) {
			if len(key) > len(best) {
				best = key
			}
		}
	}
	if best == "" {
		return "", false
	}
	value := r.Mount[best]
	if !strings.HasSuffix(best, "/") {
		return value, true
	}
	if rest, ok := strings.CutPrefix(rel, best); ok {
		return value + rest, true
	}
	return strings.TrimSuffix(value, "/"), true
}
