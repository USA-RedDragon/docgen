package marker

import (
	"bytes"
	"fmt"
	"strings"
)

// CheckGenerated returns an error when content, as the body of m, holds a
// comment in the form of a docgen tag, a marker or a region mark, or an HTML
// comment with no end, outside code. Wrap would change the first and the
// second would swallow the close tag of m.
func (m Marker) CheckGenerated(content string) error {
	body := "\n" + content + "\n"
	masked := maskCode(body, scope{inBody: true, indent: m.indent, closeTag: m.closeTag(), generated: true})
	if loc := tagLike.FindIndex(masked); loc != nil {
		return fmt.Errorf("the text holds the comment %s, which would be a docgen marker or region mark in the page", commentAt(body, loc[0]))
	}
	for from := 0; ; {
		i := bytes.Index(masked[from:], []byte("<!--"))
		if i < 0 {
			return nil
		}
		at := from + i
		if !bytes.Contains(masked[at+4:], []byte("-->")) {
			return fmt.Errorf("the text holds the HTML comment %s, which has no end and would hide the rest of the page", commentAt(body, at))
		}
		from = at + 4
	}
}

// commentAt returns the line of text from offset at, to the end of the comment
// there when that ends on the line.
func commentAt(text string, at int) string {
	if at > 0 && text[at-1] == '\\' {
		at--
	}
	line := text[at:]
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	if i := strings.Index(line, "-->"); i >= 0 {
		line = line[:i+3]
	}
	return strings.TrimSpace(line)
}

// Wrap returns content as the body of m: as is for an inline marker, and
// otherwise on the lines between the open and the close tag. Outside code, each
// comment opener in the form of a docgen tag becomes "&lt;!--", so that the
// body holds no tag and parses the same way on the next run.
func (m Marker) Wrap(content string) string {
	body := content
	if !m.inline {
		body = "\n" + strings.TrimRight(content, "\n") + "\n"
		if content == "" {
			body = "\n"
		}
	}
	for {
		next := m.neutralize(body)
		if next == body {
			return body
		}
		body = next
	}
}

// neutralize replaces the comment openers of one pass. A replaced opener at the
// start of a line no longer ends a paragraph, which can move the code spans
// after it, so Wrap repeats the pass until nothing changes.
func (m Marker) neutralize(body string) string {
	masked := maskCode(body, scope{inBody: true, indent: m.indent, closeTag: m.closeTag(), generated: true})
	var b strings.Builder
	last := 0
	for _, loc := range tagLike.FindAllIndex(masked, -1) {
		start := loc[0]
		if start > 0 && masked[start-1] == '\\' {
			start--
		}
		b.WriteString(body[last:start])
		b.WriteString("&lt;")
		last = loc[0] + 1
	}
	b.WriteString(body[last:])
	return b.String()
}
