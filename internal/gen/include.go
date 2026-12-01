package gen

import (
	"context"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/USA-RedDragon/docgen/internal/links"
	"github.com/USA-RedDragon/docgen/internal/marker"
)

// maxLevel is the deepest level of a Markdown heading.
const maxLevel = 6

// An includeHandler is a docgen:include marker: the Markdown file at the path
// file, or its section with the heading section, with its headings moved to fit
// under the heading before the marker, or with its top headings at the given
// level when that is not 0, and its relative links made to work from the page of the marker.
type includeHandler struct {
	noPlan
	file    string
	section string
	level   int
}

func (h *includeHandler) Bind(a *marker.Args) {
	h.file = a.Required(argFile)
	h.section, _ = a.Optional("section")
	if v, ok := a.Optional("level"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxLevel {
			a.Fail(fmt.Sprintf("level= must be a number from 1 to %d", maxLevel))
		}
		h.level = n
	}
	a.NonEmpty("section")
}

// An edit replaces the text from start to end of the included text.
type edit struct {
	start int
	end   int
	text  string
}

// applyEdits returns text with the edits, which do not overlap.
func applyEdits(text string, edits []edit) string {
	slices.SortStableFunc(edits, func(a, b edit) int { return a.start - b.start })
	var b strings.Builder
	last := 0
	for _, e := range edits {
		b.WriteString(text[last:e.start])
		b.WriteString(e.text)
		last = e.end
	}
	b.WriteString(text[last:])
	return b.String()
}

func (h *includeHandler) fill(_ context.Context, j job) (string, []outFile, error) {
	if filepath.Ext(h.file) != ".md" {
		return "", nil, fmt.Errorf("file=%s is not a Markdown page; it must end in .md", h.file)
	}
	full, err := j.repoPath(h.file)
	if err != nil {
		return "", nil, err
	}
	src, err := j.source(full)
	if err != nil {
		return "", nil, err
	}
	text := marker.Unwrap(string(src))
	heads := links.Headings(text)
	start, end, err := h.part(text, heads)
	if err != nil {
		return "", nil, err
	}
	part := text[start:end]
	var inPart []links.Heading
	for _, hd := range heads {
		if hd.Start >= start && hd.Start < end {
			inPart = append(inPart, hd)
		}
	}
	*j.readPage = true
	pageText, bodyStart, bodyEnd := h.pageText(j)
	headEdits, err := h.shift(part, pageText[:bodyStart])
	if err != nil {
		return "", nil, err
	}
	ids := finalIDs(j.m, applyEdits(part, slices.Clone(headEdits)), pageText[:bodyStart], pageText[bodyEnd:])
	r := rebase{j: j, source: full, ids: map[string]string{}}
	for k, hd := range inPart {
		if k < len(ids) {
			r.ids[hd.ID] = ids[k]
		}
	}
	edits := headEdits
	for _, l := range links.Scan(part) {
		if l.Undefined {
			continue
		}
		target, err := r.target(l)
		if err != nil {
			return "", nil, err
		}
		if target != l.Target {
			edits = append(edits, edit{l.Start, l.End, target})
		}
	}
	out := strings.Trim(applyEdits(part, edits), "\n")
	if strings.TrimSpace(out) == "" {
		return "", nil, fmt.Errorf("%s holds no text", h.file)
	}
	return out, nil, nil
}

// part returns the offsets of the included text in text: the section of
// h.section, or all of text.
func (h *includeHandler) part(text string, heads []links.Heading) (int, int, error) {
	if h.section == "" {
		return 0, len(text), nil
	}
	var found []int
	for i, hd := range heads {
		match := hd.Plain() == h.section || strings.TrimSpace(hd.Text) == h.section
		if id, ok := strings.CutPrefix(h.section, "#"); ok {
			match = hd.ID == id
		}
		if match {
			found = append(found, i)
		}
	}
	switch len(found) {
	case 0:
		var names []string
		for _, hd := range heads {
			names = append(names, strconv.Quote(hd.Plain()))
		}
		if len(names) == 0 {
			return 0, 0, fmt.Errorf("%s has no heading", h.file)
		}
		return 0, 0, fmt.Errorf("%s has no heading %q; its headings are %s", h.file, h.section, strings.Join(names, ", "))
	case 1:
	default:
		var places []string
		for _, i := range found {
			places = append(places, fmt.Sprintf("line %d (section=#%s)", heads[i].Line, heads[i].ID))
		}
		return 0, 0, fmt.Errorf("%s has more than one heading %q, at %s; give its anchor", h.file, h.section, strings.Join(places, " and "))
	}
	hd := heads[found[0]]
	start := strings.LastIndexByte(text[:hd.Start], '\n') + 1
	end := len(text)
	for _, next := range heads[found[0]+1:] {
		if next.Level <= hd.Level {
			end = strings.LastIndexByte(text[:next.Start], '\n') + 1
			break
		}
	}
	return start, end, nil
}

// pageText returns the text of the page of the marker in this render pass, and
// the offsets of the body of the marker in it.
func (h *includeHandler) pageText(j job) (string, int, int) {
	text, ok := j.pass.texts[j.pg.key]
	if !ok || text == j.pg.raw {
		return j.pg.text, j.m.Start, j.m.End
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	index := slices.IndexFunc(j.pg.markers, func(m pageMarker) bool { return m.Start == j.m.Start })
	ms, err := marker.Parse(text, func(kind string) marker.Binder { return newHandler(kind) })
	if err != nil || index < 0 || index >= len(ms) || len(ms) != len(j.pg.markers) {
		return j.pg.text, j.m.Start, j.m.End
	}
	return text, ms[index].Start, ms[index].End
}

// shift returns the edits that move the headings of part, so that its top
// level is h.level, or one below the last heading of before.
func (h *includeHandler) shift(part, before string) ([]edit, error) {
	heads := links.Headings(part)
	if len(heads) == 0 {
		return nil, nil
	}
	target := h.level
	if target == 0 {
		target = 1
		if prev := links.Headings(before); len(prev) > 0 {
			target = prev[len(prev)-1].Level + 1
		}
	}
	top := maxLevel
	for _, hd := range heads {
		top = min(top, hd.Level)
	}
	by := target - top
	var edits []edit
	for _, hd := range heads {
		level := hd.Level + by
		if level > maxLevel {
			return nil, fmt.Errorf("heading %q of %s would be at level %d, below the last level %d; give a smaller level=", hd.Plain(), h.file, level, maxLevel)
		}
		if by == 0 {
			continue
		}
		edits = append(edits, levelEdits(part, hd, level)...)
	}
	return edits, nil
}

// levelEdits returns the edits that make the heading hd of text a heading of
// level, in ATX form.
func levelEdits(text string, hd links.Heading, level int) []edit {
	hashes := strings.Repeat("#", level)
	if !hd.Setext {
		at := hd.Start + strings.IndexByte(text[hd.Start:hd.End], '#')
		n := len(text[at:hd.End]) - len(strings.TrimLeft(text[at:hd.End], "#"))
		return []edit{{at, at + n, hashes}}
	}
	underline := strings.LastIndexByte(text[hd.Start:hd.End], '\n') + hd.Start
	edits := []edit{{hd.Start, hd.Start, hashes + " "}, {underline, hd.End, ""}}
	for i := hd.Start; i < underline; i++ {
		if text[i] == '\n' {
			end := i + 1
			for end < underline && (text[end] == ' ' || text[end] == '\t' || text[end] == '>') {
				end++
			}
			edits = append(edits, edit{i, end, " "})
		}
	}
	return edits
}

// finalIDs returns the anchors that the headings of content get in the page with
// before and after around the body of m, in the order of content.
func finalIDs(m marker.Marker, content, before, after string) []string {
	body := m.Wrap(content)
	var ids []string
	for _, hd := range links.Headings(before + body + after) {
		if hd.Start >= len(before) && hd.Start < len(before)+len(body) {
			ids = append(ids, hd.ID)
		}
	}
	return ids
}

// A rebase makes the links of an included text work from the page of the
// marker: source is the path of the included file, and ids maps each anchor of
// a heading of the included text to its anchor in the page of the marker.
type rebase struct {
	j      job
	source string
	ids    map[string]string
}

// target returns the new destination of the link l of the included text.
func (r rebase) target(l links.Link) (string, error) {
	p, fragment, local := links.Split(l.Target)
	if !local {
		return l.Target, nil
	}
	resolved := r.source
	switch {
	case strings.HasPrefix(p, "/"):
		resolved = filepath.Join(r.j.mod.Root, filepath.FromSlash(p))
	case p != "":
		resolved = filepath.Join(filepath.Dir(r.source), filepath.FromSlash(p))
	}
	if canonical(resolved) == canonical(r.source) {
		if id, ok := r.ids[fragment]; ok {
			return "#" + id, nil
		}
	}
	suffix := ""
	if _, raw, ok := strings.Cut(l.Target, "#"); ok {
		suffix = "#" + raw
	}
	if o := r.j.origin; o != nil {
		return r.remote(o, l, resolved, suffix)
	}
	if strings.HasPrefix(p, "/") {
		return l.Target, nil
	}
	return r.local(resolved, l.Target, suffix)
}

// local returns the path of the file resolved, the destination of the link
// target, relative to the directory of the page of the marker, with suffix
// after it.
func (r rebase) local(resolved, target, suffix string) (string, error) {
	rel, err := filepath.Rel(filepath.Dir(r.j.pg.path), resolved)
	if err != nil {
		return "", err
	}
	if p, _, _ := links.Split(target); strings.HasSuffix(p, "/") {
		rel += "/"
	}
	return escapePath(filepath.ToSlash(rel)) + suffix, nil
}

// remote returns the URL at the commit of o of the file resolved, the target of
// the link l, with suffix after it.
func (r rebase) remote(o *origin, l links.Link, resolved, suffix string) (string, error) {
	rel, err := filepath.Rel(r.j.mod.Root, resolved)
	if err != nil || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("the link %s leaves repo %s", l.Target, o.name)
	}
	if local, ok := o.repo.MountPath(path.Clean(filepath.ToSlash(rel))); ok {
		return r.local(filepath.Join(o.root, filepath.FromSlash(local)), l.Target, suffix)
	}
	if o.web == "" {
		return "", fmt.Errorf("the link %s needs the web URL of repo %s; set web: of repos.%s in %s", l.Target, o.name, o.name, r.j.varsFile)
	}
	kind := "blob"
	if l.Image {
		kind = "raw"
	}
	return o.web + "/" + kind + "/" + o.sha + "/" + escapePath(path.Clean(filepath.ToSlash(rel))) + suffix, nil
}

// escapePath returns the slash path p with each part escaped for a URL.
func escapePath(p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		parts[i] = url.PathEscape(s)
	}
	return strings.Join(parts, "/")
}
