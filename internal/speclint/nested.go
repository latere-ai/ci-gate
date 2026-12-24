// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: MIT

package speclint

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"latere.ai/x/ci-gate/internal/config"
)

// In a nested tree a spec is named by its slash path below the spec
// directory, and an archived spec by its path below the archive, which is the
// path it had when it was live. The name is therefore the same on both sides
// of the archive boundary, and an edge or an ancestor is looked up by name
// without asking which side holds the file.

// nestedNames lists the spec files below dir by slash path, sorted.
//
// It does not enter the archive or a directory whose name starts with a dot,
// and it leaves out the index and the excluded files. In the archive, which is
// walked with archive set, the file at the index's own relative path is the
// archive's index and is left out too. A directory that is not there holds
// nothing.
func nestedNames(cfg config.Spec, dir string, archive bool) ([]string, error) {
	index, _ := below(cfg.Dir, cfg.Index)
	skip := ""
	if cfg.Archive.Enabled() && !archive {
		skip = slash(cfg.Archive.Dir)
	}
	var names []string
	// An fs.FS names its files with slashes on every system.
	err := fs.WalkDir(os.DirFS(dir), ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil {
			if rel == "." && errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			if rel != "." && (strings.HasPrefix(d.Name(), ".") || rel == skip) {
				return fs.SkipDir
			}
			return nil
		}
		if path.Ext(rel) == ".md" && rel != index && !cfg.IsExcluded(rel) {
			names = append(names, rel)
		}
		return nil
	})
	sort.Strings(names)
	return names, err
}

// noSpecs is the error for a spec directory with nothing to lint. When the
// setting for nested trees is off and the subfolders hold specs, it names the
// setting, because the tree is there and the gate was not told to read it.
func noSpecs(cfg config.Spec, dir string) error {
	if !cfg.Nested {
		names, _ := nestedNames(cfg, dir, false)
		n := 0
		for _, name := range names {
			data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
			if err != nil {
				continue
			}
			if _, err := Parse(name, string(data)); err == nil {
				n++
			}
		}
		if n > 0 {
			return fmt.Errorf("%s holds no specs of its own, and its subfolders hold %d; "+
				"set spec.nested: true in .lateregate.yaml to lint them", dir, n)
		}
	}
	return fmt.Errorf("%s holds no specs; a lint that checks nothing reports green forever", dir)
}

// CheckBothSides reports a path that names a live spec and an archived one.
// Every citation resolves by that path, so it has to name one spec.
func CheckBothSides(cfg config.Spec, active, archived []Spec) []string {
	live := map[string]bool{}
	for _, s := range active {
		live[s.Name] = true
	}
	var out []string
	for _, s := range archived {
		if live[s.Name] {
			out = append(out, fmt.Sprintf("%s: %s holds a spec at the same path; "+
				"one path names one spec, so keep one of the two", s.Name, shown(cfg, s)))
		}
	}
	return out
}

// ResolveDependencies replaces each spec's depends_on edges with the names of
// the specs they point at, and reports the edges that point inside this tree
// and at no spec. The rules that read the graph then see one spelling per
// spec, whichever way the edge was written.
//
// An edge into another repository is dropped without a report: this check
// cannot see that repository.
func ResolveDependencies(cfg config.Spec, active, archived []Spec) []string {
	known := map[string]bool{}
	folders := map[string]bool{}
	for _, side := range [][]Spec{active, archived} {
		for _, s := range side {
			known[s.Name] = true
			if first, _, ok := strings.Cut(s.Name, "/"); ok {
				folders[first] = true
			}
		}
	}
	var out []string
	for _, side := range [][]Spec{active, archived} {
		for i := range side {
			s := &side[i]
			var resolved []string
			for _, d := range s.DependsOn {
				name, inside := edgeName(cfg, known, folders, d)
				switch {
				case name == "" && inside:
					out = append(out, fmt.Sprintf("%s: depends_on %s, which is not a spec in this tree",
						shown(cfg, *s), d))
				case name != "" && !slices.Contains(resolved, name):
					resolved = append(resolved, name)
				}
			}
			s.DependsOn = resolved
		}
	}
	return out
}

// edgeName is the name of the spec an edge points at, or empty when it points
// at none, and whether the edge points inside this tree at all.
//
// An edge is read from the repository root first and from the spec directory
// second. It is inside the tree when it starts with the spec directory or the
// archive, when it is a bare file name, or when its first folder is one this
// tree has.
func edgeName(cfg config.Spec, known, folders map[string]bool, edge string) (name string, inside bool) {
	edge = path.Clean(edge)
	if leaves(edge) {
		return "", false
	}
	if slash(cfg.Dir) != "." {
		if name, _, ok := locate(cfg, edge); ok {
			if known[name] {
				return name, true
			}
			inside = true
		}
	}
	name, archived, _ := locate(cfg, path.Join(slash(cfg.Dir), edge))
	if known[name] {
		return name, true
	}
	first, _, nested := strings.Cut(edge, "/")
	return "", inside || archived || !nested || folders[first]
}

// locate names the spec a path from the repository root would hold, says
// whether that place is in the archive, and reports false for a path outside
// the spec directory and the archive.
func locate(cfg config.Spec, p string) (name string, archived, ok bool) {
	if cfg.Archive.Enabled() {
		if name, ok := below(path.Join(slash(cfg.Dir), slash(cfg.Archive.Dir)), p); ok {
			return name, true, true
		}
	}
	name, ok = below(cfg.Dir, p)
	return name, false, ok
}

// below returns p relative to dir, or an empty path and false when p is not
// inside dir. Both are paths from the same place.
func below(dir, p string) (string, bool) {
	dir, p = slash(dir), slash(p)
	if dir == "." {
		if p == "." || leaves(p) {
			return "", false
		}
		return p, true
	}
	if !strings.HasPrefix(p, dir+"/") {
		return "", false
	}
	return p[len(dir)+1:], true
}

// leaves reports whether a clean relative path points above where it starts,
// or is not relative.
func leaves(p string) bool {
	return p == ".." || strings.HasPrefix(p, "../") || strings.HasPrefix(p, "/")
}

func slash(p string) string { return path.Clean(filepath.ToSlash(p)) }

// ancestors are the specs a nested spec sits under, nearest first: a folder
// x/ beside x.md holds the children of x.md, so x/y/z.md is under x/y.md and
// x.md.
func ancestors(name string) []string {
	var out []string
	for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
		out = append(out, dir+".md")
	}
	return out
}

// shown is how a report names a spec. In a nested tree an archived spec has
// the name it had when it was live, so the report adds the archive to say
// where the file is.
func shown(cfg config.Spec, s Spec) string {
	if cfg.Nested && s.Archived {
		return cfg.Archive.Dir + "/" + s.Name
	}
	return s.Name
}
