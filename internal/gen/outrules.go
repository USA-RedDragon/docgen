package gen

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/USA-RedDragon/docgen/internal/markdown"
	"github.com/USA-RedDragon/docgen/internal/marker"
)

const (
	argEmpty = "empty"
	argExit  = "exit"
)

// maxExit is the largest exit status that exit= accepts.
const maxExit = 255

// outputRules holds the empty=, exit= and code= arguments of a marker that
// shows the output of a program. lang is the info string of the code block, and
// plain is true for code=false, which inserts the output as Markdown.
type outputRules struct {
	empty   bool
	exit    int
	hasExit bool
	lang    string
	plain   bool
	hasCode bool
}

// bindCode reads code= of a, which docgen:output has and docgen:usage does not.
// It does not count as an argument of the kind.
func (o *outputRules) bindCode(a *marker.Args) {
	o.lang = kindText
	if v, ok := a.Shared(argCode); ok {
		a.NonEmpty(argCode)
		o.hasCode = true
		if v == valueFalse {
			o.plain = true
		} else if v != "" {
			o.lang = v
		}
	}
}

// bind reads empty= and exit= of a. Neither one counts as an argument of the
// kind.
func (o *outputRules) bind(a *marker.Args) {
	if v, ok := a.Shared(argEmpty); ok {
		switch v {
		case valueTrue:
			o.empty = true
		case valueFalse:
		default:
			a.Fail("empty= is not true or false")
		}
	}
	if v, ok := a.Shared(argExit); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > maxExit || strconv.Itoa(n) != v {
			a.Fail("exit= is not a number from 0 to 255, with no sign and no leading zero")
			return
		}
		o.exit, o.hasExit = n, true
	}
}

// rejectExit records an error when the marker has exit=, for a form that runs
// no program that has an exit status to expect.
func (o *outputRules) rejectExit(a *marker.Args, form string) {
	if o.hasExit {
		a.Fail("has exit= with " + form + "; exit= goes with cmd=, exec=, example= or bin=")
	}
}

// rejectCode records an error when the marker has code=, for a form that shows
// code and not output.
func (o *outputRules) rejectCode(a *marker.Args, form string) {
	if o.hasCode {
		a.Fail("has code= with " + form + "; its code is always a rust block")
	}
}

// show returns out as the content of the body of m: a code block in the
// language of code=, or with code=false the text itself, which is an error when
// it holds a docgen marker, a region mark or an HTML comment with no end.
func (o *outputRules) show(m marker.Marker, out string) (string, error) {
	if !o.plain {
		return markdown.Fence(o.lang, out), nil
	}
	if blank(out) {
		return "", nil
	}
	if err := m.CheckGenerated(out); err != nil {
		return "", fmt.Errorf("with code=false, %w", err)
	}
	return out, nil
}

// blank reports whether out has nothing but white space.
func blank(out string) bool {
	return strings.TrimSpace(out) == ""
}

// checkEmpty returns the error for out that is empty, when the marker does not
// have empty=true. stderr is what the program wrote to its standard error, and
// merged is true when out holds the standard error too.
func (o *outputRules) checkEmpty(out, stderr string, merged bool) error {
	if o.empty || !blank(out) {
		return nil
	}
	msg := "the command printed nothing on stdout"
	if merged {
		msg = "the command printed nothing on stdout or stderr"
	}
	if strings.TrimSpace(stderr) != "" {
		msg += "; its standard error was:\n" + strings.TrimRight(stderr, "\n")
	}
	return errors.New(msg + "\nadd empty=true if the output is meant to be empty")
}

// exitError returns the error for a program that exited with status got, when
// the marker expects want, with the output that the program wrote.
func exitError(want, got int, out string) error {
	return fmt.Errorf("the command exited with status %d, expected %d\n%s", got, want, strings.TrimRight(out, "\n"))
}
