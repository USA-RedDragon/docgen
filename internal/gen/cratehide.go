package gen

import (
	"fmt"
	"strings"
)

const argHide = "hide"

// A crateColumn is a built-in column of a docgen:crates table.
type crateColumn int

const (
	colCrate crateColumn = iota
	colPath
	colKind
	colVersion
	colDepends
	colDescription
)

// numCrateColumns is the number of built-in columns.
const numCrateColumns = int(colDescription) + 1

// header returns the header of the column.
func (c crateColumn) header() string {
	switch c {
	case colPath:
		return "Path"
	case colKind:
		return "Kind"
	case colVersion:
		return "Version"
	case colDepends:
		return "Depends on"
	case colDescription:
		return "Description"
	default:
		return "Crate"
	}
}

// hideNames are the names that hide= accepts, in column order. Each name is the
// header in lower case, with the space of Depends on left out or written as -.
const hideNames = "path, kind, version, depends, depends-on, description"

// parseHide reads the comma-separated names of hide=, case-insensitively, and
// returns the columns that it hides. The Crate column cannot be hidden, and a
// column cannot be named twice.
func parseHide(list string) ([numCrateColumns]bool, error) {
	var hidden [numCrateColumns]bool
	for _, text := range strings.Split(list, ",") {
		name := strings.ToLower(strings.TrimSpace(text))
		var col crateColumn
		switch name {
		case argCrate:
			return hidden, fmt.Errorf("hide= cannot hide crate, the key column of the table")
		case "path":
			col = colPath
		case "kind":
			col = colKind
		case "version":
			col = colVersion
		case "depends", "depends-on":
			col = colDepends
		case "description":
			col = colDescription
		default:
			return hidden, fmt.Errorf("hide= name %q is not one of %s", text, hideNames)
		}
		if hidden[col] {
			return hidden, fmt.Errorf("hide= names the column %s twice", col.header())
		}
		hidden[col] = true
	}
	return hidden, nil
}

// shown returns the built-in columns that the table has, in order.
func shown(hidden [numCrateColumns]bool) []crateColumn {
	var cols []crateColumn
	for c := range hidden {
		if !hidden[c] {
			cols = append(cols, crateColumn(c))
		}
	}
	return cols
}
