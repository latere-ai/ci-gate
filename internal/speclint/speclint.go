// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: MIT

// Package speclint checks that a spec tree describes itself consistently.
//
// It exists because the index drifts: in one repository every row in
// specs/README.md read `draft`, including five specs that were built,
// deployed and serving. The table had been hand-edited a dozen times that
// day. A status column that disagrees with the code is worse than no column,
// because a reader trusts it.
//
// The checks here are the ones every spec tree needs whatever its
// vocabulary: frontmatter parses, required keys are present, status comes
// from a closed set, dependency edges resolve, the graph is acyclic, the
// index agrees with the specs, and cross-references point at something. A
// repository whose lifecycle carries more meaning than this (decision
// records, layers, outcome rules) keeps those checks itself, because they
// are conventions rather than hygiene.
package speclint

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/goccy/go-yaml"

	"latere.ai/x/ci-gate/internal/config"
)

// Spec is one parsed spec file.
type Spec struct {
	Name        string // e.g. 019-gb10-serving-target.md; in a nested tree, the slash path below the spec directory
	Title       string
	Status      string
	DependsOn   []string
	Archived    bool // sits in the tree's archive rather than beside it
	frontmatter map[string]any
	body        string
}

// Run lints the tree described by cfg, writing a report to out. The returned
// error names how many problems were found; the problems themselves are in
// the report, because a list of thirty is more useful than the first one.
func Run(cfg config.Spec, root string, out io.Writer) error {
	if cfg.Dir == "" {
		_, _ = fmt.Fprintln(out, "spec-lint: no spec.dir configured, nothing to check")
		return nil
	}
	dir := filepath.Join(root, cfg.Dir)
	specs, err := Load(cfg, dir)
	if err != nil {
		return err
	}
	if len(specs) == 0 {
		return noSpecs(cfg, dir)
	}

	archived, problems, err := LoadArchive(cfg, dir)
	if err != nil {
		return err
	}
	if cfg.Nested {
		// Before tree copies the specs, so every rule below reads the
		// resolved edges.
		problems = append(problems, CheckBothSides(cfg, specs, archived)...)
		problems = append(problems, ResolveDependencies(cfg, specs, archived)...)
	}
	// Specs on both sides of the boundary, for the rules that are about the
	// tree rather than about work in progress. A number, a dependency edge and
	// a wikilink all have to resolve across the whole tree, or retiring a spec
	// would break every citation of it.
	tree := append(append([]Spec{}, specs...), archived...)

	problems = append(problems, CheckArchive(cfg, specs, archived)...)
	problems = append(problems, CheckFrontmatter(cfg, tree)...)
	problems = append(problems, CheckVocabulary(cfg, specs)...)
	problems = append(problems, CheckStatusRequires(cfg, specs)...)
	problems = append(problems, CheckSections(cfg, specs)...)
	problems = append(problems, CheckScopedIDs(cfg, specs)...)
	problems = append(problems, CheckRegister(cfg, specs)...)
	problems = append(problems, CheckStatusLinked(cfg, specs)...)
	problems = append(problems, CheckMarker(cfg, specs)...)
	if !cfg.Nested {
		problems = append(problems, CheckDependencies(cfg, tree)...)
	}
	problems = append(problems, CheckAcyclic(tree)...)
	problems = append(problems, CheckNumbering(cfg, tree)...)
	problems = append(problems, CheckReadiness(cfg, specs)...)
	if cfg.Tables {
		problems = append(problems, CheckTables(specs)...)
	}
	if cfg.Wikilinks {
		// Cited across the whole tree, checked only on the specs still being
		// written: an archived spec's links are a record of what it pointed at.
		problems = append(problems, CheckWikilinks(specs, tree)...)
	}
	if cfg.Index != "" {
		p, err := CheckIndex(cfg, root, specs, archived)
		if err != nil {
			return err
		}
		problems = append(problems, p...)
	}

	sort.Strings(problems)
	for _, p := range problems {
		_, _ = fmt.Fprintln(out, "  "+p)
	}
	if len(problems) > 0 {
		return fmt.Errorf("%d problem(s) in %s", len(problems), dir)
	}
	if len(archived) > 0 {
		_, _ = fmt.Fprintf(out, "%d specs consistent, %d archived\n", len(specs), len(archived))
		return nil
	}
	_, _ = fmt.Fprintf(out, "%d specs consistent\n", len(specs))
	return nil
}

// Load reads and parses every spec in dir, skipping the index and anything
// the config excludes. The specs of a nested tree come from its subfolders
// too.
func Load(cfg config.Spec, dir string) ([]Spec, error) {
	names, err := specNames(cfg, dir, false)
	if err != nil {
		return nil, err
	}

	var specs []Spec
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			return nil, err
		}
		s, err := Parse(name, string(data))
		if err != nil {
			return nil, err
		}
		specs = append(specs, s)
	}
	return specs, nil
}

// specNames lists the spec files of dir, which is the archive when archive is
// set: the ones directly in it, or in a nested tree every one below it.
func specNames(cfg config.Spec, dir string, archive bool) ([]string, error) {
	if cfg.Nested {
		return nestedNames(cfg, dir, archive)
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	index := filepath.Base(cfg.Index)
	var names []string
	for _, p := range paths {
		name := filepath.Base(p)
		if cfg.IsExcluded(name) || (cfg.Index != "" && name == index) {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

// Parse splits a spec into its frontmatter and body.
//
// Only the frontmatter block is scanned for fields, so prose that mentions
// "status:" cannot be mistaken for the field.
func Parse(name, src string) (Spec, error) {
	s := Spec{Name: name, frontmatter: map[string]any{}}
	// Windows checkouts turn LF into CRLF, and a parser that matches on "\n"
	// then leaves a stray "\r" on every value.
	src = strings.ReplaceAll(src, "\r\n", "\n")
	if !strings.HasPrefix(src, "---\n") {
		return s, fmt.Errorf("%s: no frontmatter", name)
	}
	end := strings.Index(src[4:], "\n---")
	if end < 0 {
		return s, fmt.Errorf("%s: unterminated frontmatter", name)
	}
	head, body := src[4:4+end], src[4+end:]
	if err := yaml.Unmarshal([]byte(head), &s.frontmatter); err != nil {
		return s, fmt.Errorf("%s: frontmatter is not valid YAML: %w", name, err)
	}
	s.body = body
	s.Title, _ = s.frontmatter["title"].(string)
	s.Status, _ = s.frontmatter["status"].(string)
	if deps, ok := s.frontmatter["depends_on"].([]any); ok {
		for _, d := range deps {
			if v, ok := d.(string); ok && strings.TrimSpace(v) != "" {
				s.DependsOn = append(s.DependsOn, strings.TrimSpace(v))
			}
		}
	}
	return s, nil
}

// CheckFrontmatter reports specs missing a required key or using a status
// outside the configured vocabulary.
func CheckFrontmatter(cfg config.Spec, specs []Spec) []string {
	var out []string
	for _, s := range specs {
		for _, key := range cfg.Require {
			v, ok := s.frontmatter[key]
			if !ok {
				out = append(out, fmt.Sprintf("%s: frontmatter has no %s", shown(cfg, s), key))
				continue
			}
			if v == nil || strings.TrimSpace(fmt.Sprintf("%v", v)) == "" {
				out = append(out, fmt.Sprintf("%s: %s is empty", shown(cfg, s), key))
			}
		}
		if s.Status != "" && !cfg.AllowsStatus(s.Status) {
			out = append(out, fmt.Sprintf("%s: status %q is not one of %s",
				shown(cfg, s), s.Status, strings.Join(cfg.Status, "|")))
		}
	}
	return out
}

// CheckDependencies reports depends_on edges that do not resolve to a spec in
// the tree. An edge to a path outside the tree is left alone: a spec may
// legitimately depend on one in another repository, and this check cannot see
// that repository.
//
// An edge into this tree's own archive is inside it, though, and is resolved.
// Retiring a spec rewrites every edge that named it, which is exactly when a
// path is mistyped and exactly what nothing was checking.
func CheckDependencies(cfg config.Spec, specs []Spec) []string {
	known := map[string]bool{}
	archived := map[string]bool{}
	for _, s := range specs {
		if s.Archived {
			archived[s.Name] = true
			continue
		}
		known[s.Name] = true
	}
	var out []string
	for _, s := range specs {
		where := s.Name
		if s.Archived {
			where = cfg.Archive.Dir + "/" + s.Name
		}
		for _, d := range s.DependsOn {
			if name, ok := archiveHref(cfg, d); ok {
				if !archived[name] {
					out = append(out, fmt.Sprintf("%s: depends_on %s, which is not in %s/",
						where, d, cfg.Archive.Dir))
				}
				continue
			}
			if strings.Contains(d, "/") {
				continue // another repository's tree
			}
			if !known[d] && !archived[d] {
				out = append(out, fmt.Sprintf("%s: depends_on %s, which does not exist", where, d))
			}
		}
	}
	return out
}

// CheckAcyclic reports dependency cycles. A cycle makes the reading order in
// the index a lie and makes "what must land first" unanswerable.
func CheckAcyclic(specs []Spec) []string {
	deps := map[string][]string{}
	known := map[string]bool{}
	for _, s := range specs {
		known[s.Name] = true
	}
	for _, s := range specs {
		for _, d := range s.DependsOn {
			if known[d] {
				deps[s.Name] = append(deps[s.Name], d)
			}
		}
	}

	const (
		unvisited = 0
		onStack   = 1
		done      = 2
	)
	state := map[string]int{}
	var stack []string
	var out []string

	var visit func(string)
	visit = func(n string) {
		state[n] = onStack
		stack = append(stack, n)
		for _, d := range deps[n] {
			switch state[d] {
			case unvisited:
				visit(d)
			case onStack:
				if i := slices.Index(stack, d); i >= 0 {
					out = append(out, "dependency cycle: "+strings.Join(append(slices.Clone(stack[i:]), d), " -> "))
				}
			}
		}
		stack = stack[:len(stack)-1]
		state[n] = done
	}
	for _, s := range specs {
		if state[s.Name] == unvisited {
			visit(s.Name)
		}
	}
	return out
}

var wikilinkRe = regexp.MustCompile(`\[\[([^\]]+)\]\]`)

// CheckWikilinks reports [[name]] references that resolve to nothing. These
// get checked by hand otherwise, which is exactly the work that stops
// happening.
func CheckWikilinks(specs, tree []Spec) []string {
	known := map[string]bool{}
	for _, s := range tree {
		name := strings.TrimSuffix(s.Name, ".md")
		known[name] = true
		known[path.Base(name)] = true
	}
	var out []string
	for _, s := range specs {
		seen := map[string]bool{}
		for _, m := range wikilinkRe.FindAllStringSubmatch(s.body, -1) {
			target := wikilinkTarget(m[1])
			if target == "" {
				continue // [[#heading]] points inside the same spec
			}
			if !known[target] && !seen[target] {
				seen[target] = true
				out = append(out, fmt.Sprintf("%s: [[%s]] resolves to nothing", s.Name, target))
			}
		}
	}
	return out
}

// wikilinkTarget is the spec name a wikilink's inner text points at, without
// the alias after "|", the heading after "#" and the ".md" suffix.
func wikilinkTarget(inner string) string {
	name, _, _ := strings.Cut(inner, "|")
	name, _, _ = strings.Cut(name, "#")
	return strings.TrimSuffix(strings.TrimSpace(name), ".md")
}

// linkRe matches a Markdown link to a local .md file.
var linkRe = regexp.MustCompile(`\[[^\]]*\]\(([^)]+\.md)\)`)

// CheckIndex reports rows of the index that disagree with the specs they link
// to, and specs the index never lists.
//
// Finding the index rows is the whole difficulty, and two shapes make a naive
// match wrong. A spec cites other specs from prose tables, so "any table row
// with a link" reports drift that is not there. And a spec tree may document
// its own vocabulary in a legend table -- `| status | means |`, with rows that
// cite a spec or two as examples -- so "any table with a Status column" reads
// the legend's rows as claims about those specs.
//
// The rule that separates them is column order. An index row names the spec
// and then gives its status, so the link comes before the Status column. A
// legend row is about the status itself and mentions a spec afterwards. That
// also allows a tree to split its index across several tables, which forma does.
//
// Archive rows are checked for membership and resolution, not for their status
// cell. An index writes that cell as a location -- `archived (superseded)`
// where the frontmatter says `superseded` -- which is a different claim from
// the one the frontmatter makes. Comparing them would force every tree onto
// one label vocabulary and catch no error.
//
// In a nested tree a link is read relative to the index file, a row covers the
// children of the spec it names as well as the spec, and an archived spec may
// be listed in a table with a Spec column and no Status column: the status
// cell of an archive row is not read, so a table without one says as much.
func CheckIndex(cfg config.Spec, root string, specs, archived []Spec) ([]string, error) {
	path := filepath.Join(root, cfg.Index)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	byName := map[string]Spec{}
	for _, s := range specs {
		byName[s.Name] = s
	}
	inArchive := map[string]bool{}
	for _, s := range archived {
		inArchive[s.Name] = true
	}
	// archiveRows counts the rows pointing into the archive, which is how the
	// index says whether it covers one.
	archiveRows := 0

	var out []string
	listed := map[string]bool{}
	rows := 0
	// archiveRow holds a row into the archive to a file that is there.
	//
	// Moving a spec across the boundary leaves its row behind. In a nested
	// tree the name is the same on both sides, so such a row still says which
	// spec it means: the stale link is reported, here and for a live row
	// below, and the spec counts as listed.
	archiveRow := func(name string) {
		_, live := byName[name]
		switch {
		case inArchive[name]:
			listed[name] = true
		case cfg.Nested && live:
			listed[name] = true
			out = append(out, fmt.Sprintf("%s: row links to %s/%s, which has moved to %s",
				cfg.Index, cfg.Archive.Dir, name, name))
		default:
			out = append(out, fmt.Sprintf("%s: row links to %s/%s, which is not there",
				cfg.Index, cfg.Archive.Dir, name))
		}
	}
	// statusCol is the Status column of the table being read, or -1 when the
	// current table has none.
	statusCol := -1
	// specCol is the Spec column of a table with no Status column, read in a
	// nested tree only.
	specCol := -1
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for i, line := range lines {
		if !isTableRow(line) {
			statusCol, specCol = -1, -1
			continue
		}
		if col, ok := headerColumn(line, i, lines, "status"); ok {
			statusCol = col
			continue
		}
		if col, ok := headerColumn(line, i, lines, "spec"); ok && cfg.Nested {
			specCol = col
			continue
		}
		if (statusCol < 0 && specCol < 0) || isSeparator(line) {
			continue
		}
		cells := rowCells(line)
		linkCol, href := linkCell(cells)
		target, side := indexTarget(cfg, href)
		if statusCol < 0 {
			// A row here does not turn on the rule that the index covers the
			// whole archive: a prose table with a Spec column has the same
			// shape, and one citation is not an index.
			if linkCol != specCol || side != inTheArchive {
				continue
			}
			archiveRow(target)
			continue
		}
		if linkCol < 0 || linkCol >= statusCol {
			continue // prose citation, or a legend row about the status itself
		}
		if side == inTheArchive {
			rows++
			archiveRows++
			archiveRow(target)
			continue
		}
		// The index cannot be asked to agree with a file the lint does not
		// read, the same way a depends_on edge into another repository is left
		// alone.
		if side == elsewhere {
			continue
		}
		rows++
		spec, ok := byName[target]
		if !ok && cfg.Nested && inArchive[target] {
			listed[target] = true
			out = append(out, fmt.Sprintf("%s: row links to %s, which has moved to %s/%s",
				cfg.Index, target, cfg.Archive.Dir, target))
			continue
		}
		if !ok {
			out = append(out, fmt.Sprintf("%s: row links to %s, which is not a spec in the tree", cfg.Index, target))
			continue
		}
		listed[target] = true
		if statusCol >= len(cells) {
			out = append(out, fmt.Sprintf("%s: the row for %s has no status cell", cfg.Index, target))
			continue
		}
		// With a vocabulary the cell must be the status exactly. Without one
		// there is no spelling to hold the index to, so "Complete" over
		// "complete" agrees and only a different word is drift.
		got := strings.Trim(cells[statusCol], "*_`")
		same := got == spec.Status
		if len(cfg.Status) == 0 {
			same = strings.EqualFold(got, spec.Status)
		}
		if !same {
			out = append(out, fmt.Sprintf("%s: row says %s is %q; the spec says %q",
				cfg.Index, target, got, spec.Status))
		}
	}
	if rows == 0 {
		return nil, fmt.Errorf("%s lists no specs; has the table shape changed?", path)
	}
	reachable := func(name string) bool {
		if listed[name] {
			return true
		}
		// A row for a parent leads a reader to its children.
		return cfg.Nested && slices.ContainsFunc(ancestors(name), func(a string) bool { return listed[a] })
	}
	// A spec absent from the index is invisible.
	for _, s := range specs {
		if !reachable(s.Name) {
			out = append(out, fmt.Sprintf("%s: %s is not listed", cfg.Index, s.Name))
		}
	}
	// Whether an index covers the archive is the tree's own decision, and the
	// index states it by what it holds. One that lists archived specs is an
	// index of the whole tree and has to be complete, or a reader cannot tell
	// a retired spec from one that was never written down. One that lists none
	// is an index of the live work, and asking it for the archive would be
	// this tool choosing between two defensible conventions.
	if archiveRows > 0 {
		for _, s := range archived {
			if !reachable(s.Name) {
				out = append(out, fmt.Sprintf("%s: %s/%s is not listed, and this index "+
					"lists %d other archived spec(s)", cfg.Index, cfg.Archive.Dir, s.Name, archiveRows))
			}
		}
	}
	return out, nil
}

// linkSide is where a link in the index leads.
type linkSide int

const (
	elsewhere     linkSide = iota // a file the lint does not read
	besideTheRest                 // where the live specs are
	inTheArchive
)

// indexTarget names the spec a link in the index points at, and says on which
// side of the archive boundary it looks for it.
func indexTarget(cfg config.Spec, href string) (string, linkSide) {
	if !cfg.Nested {
		if name, ok := archiveHref(cfg, href); ok {
			return name, inTheArchive
		}
		// A subdirectory other than the archive is outside the linted set:
		// Load never reads those.
		if strings.Contains(href, "/") {
			return "", elsewhere
		}
		return filepath.Base(href), besideTheRest
	}
	if strings.Contains(href, "://") || strings.HasPrefix(href, "/") {
		return "", elsewhere
	}
	name, archived, ok := locate(cfg, path.Join(path.Dir(slash(cfg.Index)), href))
	switch {
	case !ok:
		return "", elsewhere
	case archived:
		return name, inTheArchive
	}
	return name, besideTheRest
}

// linkCell returns the index of the first cell holding a link to a .md file,
// and the link.
func linkCell(cells []string) (int, string) {
	for i, c := range cells {
		if m := linkRe.FindStringSubmatch(c); m != nil {
			return i, m[1]
		}
	}
	return -1, ""
}

func isTableRow(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "|")
}

// isSeparator matches the |---|---| line under a table header.
var separatorRe = regexp.MustCompile(`^\|[\s:|-]+\|?$`)

func isSeparator(line string) bool {
	return separatorRe.MatchString(strings.TrimSpace(line))
}

// headerColumn reports the column with the given title in a header row, if
// this row is a header (the next line is a separator) and it has one.
func headerColumn(line string, i int, lines []string, title string) (int, bool) {
	if i+1 >= len(lines) || !isSeparator(lines[i+1]) {
		return 0, false
	}
	for col, cell := range rowCells(line) {
		if strings.EqualFold(cell, title) {
			return col, true
		}
	}
	return 0, false
}

// rowCells splits a table row into its trimmed cells.
func rowCells(line string) []string {
	parts := strings.Split(strings.TrimSpace(line), "|")
	if len(parts) < 2 {
		return nil
	}
	parts = parts[1:]
	if strings.TrimSpace(parts[len(parts)-1]) == "" {
		parts = parts[:len(parts)-1]
	}
	cells := make([]string, len(parts))
	for i, p := range parts {
		cells[i] = strings.TrimSpace(p)
	}
	return cells
}
