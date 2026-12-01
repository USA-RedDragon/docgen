package marker

import (
	"regexp"
	"strings"
)

// anyTag matches an open tag, a close tag or a region mark.
var anyTag = regexp.MustCompile(openPattern + `|<!-- /docgen:[a-z]+ -->|<!--\s*docgen:(?:end\s*|region \S+\s+)-->`)

// Unwrap returns text, a page with LF line endings, with no marker tags and no
// region marks outside code: the body of each marker stays, as the last update
// wrote it. A line that holds only a tag, apart from white space and block
// quote marks, goes with its line ending.
func Unwrap(text string) string {
	masked := MaskCode(text)
	var b strings.Builder
	last := 0
	for _, loc := range anyTag.FindAllStringIndex(masked, -1) {
		start, end := loc[0], loc[1]
		lineStart := strings.LastIndexByte(text[:start], '\n') + 1
		lineEnd := len(text)
		if i := strings.IndexByte(text[end:], '\n'); i >= 0 {
			lineEnd = end + i
		}
		if start < last {
			continue
		}
		if strings.Trim(text[lineStart:start], " \t>") == "" && strings.TrimSpace(text[end:lineEnd]) == "" && lineStart >= last {
			start, end = lineStart, min(lineEnd+1, len(text))
		}
		b.WriteString(text[last:start])
		last = end
	}
	b.WriteString(text[last:])
	return b.String()
}
