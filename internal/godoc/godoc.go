// Package godoc writes Go doc comments as Markdown.
package godoc

import (
	"errors"
	"fmt"
	"go/ast"
	"go/doc"
	"go/doc/comment"
	"regexp"
	"slices"
	"strings"

	"github.com/USA-RedDragon/docgen/internal/load"
	"github.com/USA-RedDragon/docgen/internal/markdown"
	"github.com/USA-RedDragon/docgen/internal/types"
)

// Markdown returns the doc of name in pi as Markdown, or the package doc when
// name is "". A section other than "" selects the text below that heading.
func Markdown(pi *load.Package, name, section string) (string, error) {
	text, err := docText(pi, name)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("no doc comment for %s", describe(pi, name))
	}
	d := pi.Doc.Parser().Parse(text)
	if section != "" {
		var blocks []comment.Block
		in := false
		for _, b := range d.Content {
			if h, ok := b.(*comment.Heading); ok {
				if in {
					break
				}
				in = headingText(h) == section
				continue
			}
			if in {
				blocks = append(blocks, b)
			}
		}
		if !in && len(blocks) == 0 {
			return "", fmt.Errorf("no heading # %s in the doc of %s", section, describe(pi, name))
		}
		if len(blocks) == 0 {
			return "", fmt.Errorf("heading # %s in the doc of %s has no text", section, describe(pi, name))
		}
		d.Content = blocks
	}
	p := pi.Doc.Printer()
	p.DocLinkURL = func(l *comment.DocLink) string {
		c := *l
		if c.ImportPath == "" {
			c.ImportPath = pi.Path
		}
		return c.DefaultURL("https://pkg.go.dev")
	}
	p.HeadingLevel = 3
	p.HeadingID = func(*comment.Heading) string { return "" }
	return codeSpans(strings.TrimRight(string(p.Markdown(d)), "\n")), nil
}

func headingText(h *comment.Heading) string {
	var b strings.Builder
	for _, t := range h.Text {
		inlineText(&b, t)
	}
	return b.String()
}

func inlineText(b *strings.Builder, t comment.Text) {
	switch x := t.(type) {
	case comment.Plain:
		b.WriteString(string(x))
	case comment.Italic:
		b.WriteString(string(x))
	case *comment.Link:
		for _, y := range x.Text {
			inlineText(b, y)
		}
	case *comment.DocLink:
		for _, y := range x.Text {
			inlineText(b, y)
		}
	}
}

func describe(pi *load.Package, name string) string {
	if name == "" {
		return "package " + pi.Path
	}
	return name + " in " + pi.Path
}

func docText(pi *load.Package, name string) (string, error) {
	if name == "" {
		return pi.Doc.Doc, nil
	}
	typ, member, _ := strings.Cut(name, ".")
	if t := docType(pi, typ); t != nil {
		if member == "" {
			return t.Doc, nil
		}
		return memberDoc(pi, t, member)
	}
	if d, ok := funcDoc(pi, name); ok {
		return d, nil
	}
	if d, ok := types.ValueDoc(pi, name); ok {
		return d, nil
	}
	return "", fmt.Errorf("no doc for %s", describe(pi, name))
}

func docType(pi *load.Package, name string) *doc.Type {
	for _, t := range pi.Doc.Types {
		if t.Name == name {
			return t
		}
	}
	return nil
}

// memberDoc returns the doc of the method or the field name of the type t of
// pi. A field is a field of the struct of the declaration of t. A promoted
// field, of an embedded struct, is an error that names the type that declares
// it.
func memberDoc(pi *load.Package, t *doc.Type, name string) (string, error) {
	var method *doc.Func
	for _, f := range t.Methods {
		if f.Name == name {
			method = f
		}
	}
	fields := types.DeclFields(t)
	i := slices.IndexFunc(fields, func(f types.DeclField) bool { return f.Name == name })
	switch {
	case method != nil && i >= 0:
		return "", fmt.Errorf("%s.%s in %s names both a field and a method of %s", t.Name, name, pi.Path, t.Name)
	case method != nil:
		return method.Doc, nil
	case i >= 0:
		return fields[i].Doc, nil
	}
	if owner := promotedFrom(pi, fields, name, map[string]bool{t.Name: true}); owner != "" {
		return "", fmt.Errorf("%s.%s in %s is a promoted field of %s, which %s embeds; give name=%s.%s", t.Name, name, pi.Path, owner, t.Name, owner, name)
	}
	var fieldNames, methodNames []string
	for _, f := range fields {
		fieldNames = append(fieldNames, f.Name)
	}
	for _, f := range t.Methods {
		methodNames = append(methodNames, f.Name)
	}
	msg := fmt.Sprintf("type %s in %s has no field or method %s", t.Name, pi.Path, name)
	var parts []string
	if len(fieldNames) > 0 {
		parts = append(parts, "its fields are "+strings.Join(fieldNames, ", "))
	}
	if len(methodNames) > 0 {
		parts = append(parts, "its methods are "+strings.Join(methodNames, ", "))
	}
	if len(parts) == 0 {
		return "", errors.New(msg + "; it has no fields and no methods")
	}
	msg += "; " + strings.Join(parts, ", and ")
	if slices.ContainsFunc(fields, func(f types.DeclField) bool { return f.Embedded }) {
		msg += "; a promoted field is not a name here, so give the type that declares it"
	}
	return "", errors.New(msg)
}

// promotedFrom returns the type of pi that declares the field name, which the
// embedded fields of fields promote, or "" when none does. seen holds the
// types on the way, so that a loop of embedded types ends.
func promotedFrom(pi *load.Package, fields []types.DeclField, name string, seen map[string]bool) string {
	for _, f := range fields {
		if !f.Embedded || seen[f.Name] {
			continue
		}
		x := ast.Unparen(f.Type)
		if star, ok := x.(*ast.StarExpr); ok {
			x = star.X
		}
		if _, other := x.(*ast.SelectorExpr); other {
			continue
		}
		t := docType(pi, f.Name)
		if t == nil {
			continue
		}
		seen[f.Name] = true
		inner := types.DeclFields(t)
		if slices.ContainsFunc(inner, func(g types.DeclField) bool { return g.Name == name }) {
			return t.Name
		}
		if owner := promotedFrom(pi, inner, name, seen); owner != "" {
			return owner
		}
	}
	return ""
}

// funcDoc returns the doc of the package-level func name of pi, a constructor
// of a type included.
func funcDoc(pi *load.Package, name string) (string, bool) {
	for _, f := range pi.Doc.Funcs {
		if f.Name == name {
			return f.Doc, true
		}
	}
	for _, t := range pi.Doc.Types {
		for _, f := range t.Funcs {
			if f.Name == name {
				return f.Doc, true
			}
		}
	}
	return "", false
}

var (
	escapedSpan = regexp.MustCompile("\\\\`([^`\n]+?)\\\\`")
	escapedChar = regexp.MustCompile("\\\\([!-/:-@\\[-`{-~])")
)

// codeSpans turns text in backticks into code spans. A doc comment has no
// syntax for inline code, so the printer escapes the backticks. Code blocks are
// not escaped, so they stay as they are.
func codeSpans(md string) string {
	lines := strings.Split(md, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "\t") {
			continue
		}
		lines[i] = escapedSpan.ReplaceAllStringFunc(line, func(span string) string {
			inner := escapedSpan.FindStringSubmatch(span)[1]
			return markdown.CodeSpan(escapedChar.ReplaceAllString(inner, "$1"))
		})
	}
	return strings.Join(lines, "\n")
}
