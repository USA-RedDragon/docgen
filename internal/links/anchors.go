package links

import (
	"html"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

var (
	idAttr      = regexp.MustCompile(`<[a-zA-Z][^<>]*?\sid\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'<>]+))`)
	nameAttr    = regexp.MustCompile(`<[aA]\s[^<>]*?\bname\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'<>]+))`)
	image       = regexp.MustCompile(`!\[[^\]]*\](?:\([^)]*\)|\[[^\]]*\])`)
	linkText    = regexp.MustCompile(`\[([^\]]*)\](?:\([^)]*\)|\[[^\]]*\])`)
	htmlTag     = regexp.MustCompile(`</?[a-zA-Z][^<>]*>`)
	emphasis    = regexp.MustCompile(`(^|[^\pL\pN_])_+([^\s_](?:.*?[^\s_])??)_+($|[^\pL\pN_])`)
	htmlHeading = regexp.MustCompile(`(?is)<h[1-6](?:\s[^<>]*)?>(.*?)</h[1-6]\s*>`)
)

// Anchors returns the anchors of a page with LF line endings: the id of each
// heading by the rules of GitHub, HTML headings included, and each id= attribute
// and <a name= attribute.
func Anchors(text string) map[string]bool {
	text = strings.TrimPrefix(text, byteOrderMark)
	pg := parseBlocks(text)
	out := map[string]bool{}
	for _, h := range headingIDs(text, pg) {
		out[h.ID] = true
	}
	for _, re := range []*regexp.Regexp{idAttr, nameAttr} {
		for _, m := range re.FindAllSubmatch(pg.masked, -1) {
			out[string(m[1])+string(m[2])+string(m[3])] = true
		}
	}
	return out
}

// plain returns the Markdown text s as it renders, with no inline syntax.
func plain(s string) string {
	s = image.ReplaceAllString(s, "")
	s = linkText.ReplaceAllString(s, "$1")
	s = htmlTag.ReplaceAllString(s, "")
	for {
		next := emphasis.ReplaceAllString(s, "$1$2$3")
		if next == s {
			break
		}
		s = next
	}
	return html.UnescapeString(escape.ReplaceAllString(s, "$1"))
}

// backticks returns the length of the run of backticks at offset i of s.
func backticks(s string, i int) int {
	n := 0
	for i+n < len(s) && s[i+n] == '`' {
		n++
	}
	return n
}

// spanClose returns the offset of the run of exactly n backticks from offset i of s,
// or -1.
func spanClose(s string, i, n int) int {
	for i < len(s) {
		run := backticks(s, i)
		if run == n {
			return i
		}
		i += max(run, 1)
	}
	return -1
}

// spanText returns the text of a code span with the content s: one space at each
// end goes when both ends hold one and s is not all spaces.
func spanText(s string) string {
	if len(s) > 2 && s[0] == ' ' && s[len(s)-1] == ' ' && strings.TrimSpace(s) != "" {
		return s[1 : len(s)-1]
	}
	return s
}

// rendered returns the heading text s as it renders: its code spans as they are,
// and the rest with no inline syntax.
func rendered(s string) string {
	var text strings.Builder
	last := 0
	for i := 0; i < len(s); {
		n := backticks(s, i)
		if n == 0 {
			i++
			continue
		}
		end := spanClose(s, i+n, n)
		if end < 0 {
			i += n
			continue
		}
		text.WriteString(plain(s[last:i]))
		text.WriteString(spanText(s[i+n : end]))
		i = end + n
		last = i
	}
	text.WriteString(plain(s[last:]))
	return text.String()
}

// slug returns the anchor of the heading text s without its number: lower case,
// with no character but word characters, hyphens and spaces, and with a hyphen for
// each space. Text that renders as nothing leaves the spaces around it.
func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(rendered(comment.ReplaceAllString(s, ""))) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || unicode.In(r, unicode.L, unicode.M, unicode.Nd, unicode.Nl, unicode.Pc, unicode.Other_Alphabetic):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// A Heading is a Markdown heading of a page. Start is the offset of its first
// line after the prefixes of its containers, and End the offset of the end of
// its last line. Text is its Markdown text, Level its level from 1 to 6, and ID
// its anchor by the rules of GitHub. Setext is true for a heading underlined
// with = or -.
type Heading struct {
	Start  int
	End    int
	Line   int
	Level  int
	Text   string
	ID     string
	Setext bool
}

// Plain returns the text of h as it renders, with no inline syntax.
func (h Heading) Plain() string {
	return strings.TrimSpace(rendered(comment.ReplaceAllString(h.Text, "")))
}

// Headings returns the Markdown headings of a page with LF line endings, in page
// order. The IDs count the HTML headings too, as Anchors does.
func Headings(text string) []Heading {
	trimmed := strings.TrimPrefix(text, byteOrderMark)
	shift := len(text) - len(trimmed)
	var out []Heading
	for _, h := range headingIDs(trimmed, parseBlocks(trimmed)) {
		if h.Level == 0 {
			continue
		}
		h.Start += shift
		h.End += shift
		h.Line = strings.Count(text[:h.Start], "\n") + 1
		out = append(out, h)
	}
	return out
}

// headingIDs returns the headings of the page pg with the text text, HTML
// headings included with level 0, in page order with their IDs.
func headingIDs(text string, pg *blocks) []Heading {
	heads := slices.Clone(pg.headings)
	for _, m := range htmlHeading.FindAllSubmatchIndex(pg.masked, -1) {
		heads = append(heads, heading{at: m[0], text: strings.TrimSpace(text[m[2]:m[3]]), end: m[1]})
	}
	sort.SliceStable(heads, func(i, j int) bool { return heads[i].at < heads[j].at })
	seen := map[string]bool{}
	counts := map[string]int{}
	out := make([]Heading, 0, len(heads))
	for _, h := range heads {
		base := slug(h.text)
		id := base
		for seen[id] {
			counts[base]++
			id = base + "-" + strconv.Itoa(counts[base])
		}
		seen[id] = true
		out = append(out, Heading{Start: h.at, End: h.end, Level: h.level, Text: h.text, ID: id, Setext: h.setext})
	}
	return out
}
