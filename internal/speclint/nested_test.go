// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: MIT

package speclint

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"latere.ai/x/ci-gate/internal/config"
)

// nestedCfg is archiveCfg() over a nested tree.
func nestedCfg() config.Spec {
	c := archiveCfg()
	c.Nested = true
	return c
}

// files is a tree by slash path below the repository root.
type files map[string]string

// with returns the tree with more files, or other contents for some.
func (f files) with(more files) files {
	out := maps.Clone(f)
	maps.Copy(out, more)
	return out
}

// without returns the tree with some files gone.
func (f files) without(names ...string) files {
	out := maps.Clone(f)
	for _, n := range names {
		delete(out, n)
	}
	return out
}

func write(t *testing.T, f files) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range f {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func dependsOn(edges ...string) string {
	return "depends_on:\n  - " + strings.Join(edges, "\n  - ")
}

// nestedTree is consistent: a parent with a child and a grandchild, a second
// folder, and an archive that holds a parent and its child.
func nestedTree() files {
	return files{
		"specs/local/a.md":              spec("draft", dependsOn("specs/cloud/z.md")),
		"specs/local/a/b.md":            spec("draft"),
		"specs/local/a/b/c.md":          spec("draft"),
		"specs/cloud/z.md":              spec("partial"),
		"specs/.archive/local/old.md":   spec("complete"),
		"specs/.archive/local/old/k.md": spec("complete"),
		"specs/README.md": index(
			"| 1 | [A](local/a.md) | draft | x |",
			"| 2 | [Z](cloud/z.md) | partial | x |",
			"| 3 | [Old](.archive/local/old.md) | shipped | x |",
		),
	}
}

// problems are the lines of a report, trimmed.
func problems(out string) []string {
	var got []string
	for line := range strings.SplitSeq(out, "\n") {
		if strings.HasPrefix(line, "  ") {
			got = append(got, strings.TrimSpace(line))
		}
	}
	return got
}

// Each case changes the consistent tree or its configuration and names every
// problem the report must hold. An empty list is a pass.
func TestANestedTree(t *testing.T) {
	base := nestedTree()
	rows := func(more ...string) string { return base["specs/README.md"] + strings.Join(more, "\n") + "\n" }
	cases := []struct {
		name string
		tree files
		cfg  func(*config.Spec)
		want []string
	}{
		{name: "a consistent tree passes", tree: base},

		// What is read.
		{
			name: "other dot directories, the index and excluded names are not specs",
			tree: base.with(files{
				"specs/.drafts/x.md":          "no frontmatter\n",
				"specs/local/.notes/x.md":     "no frontmatter\n",
				"specs/.archive/.old/x.md":    "no frontmatter\n",
				"specs/.archive/README.md":    "the archive's index\n",
				"specs/local/NOTES.md":        "no frontmatter\n",
				"specs/.archive/cloud/one.md": "no frontmatter\n",
				"specs/cloud/one.md":          "no frontmatter\n",
				"specs/local/diagram.txt":     "not Markdown\n",
			}),
			cfg: func(c *config.Spec) { c.Exclude = []string{"NOTES.md", "cloud/one.md"} },
		},
		{
			name: "a spec in a subfolder is held to the required keys and the vocabulary, on both sides",
			tree: base.with(files{
				"specs/local/a/b.md":            "---\nstatus: draft\ntitle:\n---\n",
				"specs/local/a/b/c.md":          spec("someday"),
				"specs/.archive/local/old/k.md": "---\nstatus: complete\n---\n",
			}),
			want: []string{
				".archive/local/old/k.md: frontmatter has no title",
				"local/a/b.md: title is empty",
				`local/a/b/c.md: status "someday" is not one of draft|partial|complete`,
			},
		},
		{
			name: "an archived file that does not parse is one problem",
			tree: base.with(files{"specs/.archive/local/old/k.md": "# no frontmatter\n"}),
			want: []string{".archive/local/old/k.md: no frontmatter"},
		},

		// The archive boundary.
		{
			name: "a spec on the wrong side of the boundary",
			tree: base.with(files{
				"specs/local/a/b.md":            spec("complete"),
				"specs/.archive/local/old/k.md": spec("draft"),
			}),
			want: []string{
				`.archive/local/old/k.md: status "draft" is not terminal (complete); a spec whose work is still open belongs beside the others`,
				`local/a/b.md: status "complete" is terminal; the spec belongs in .archive/`,
			},
		},
		{
			name: "one path on both sides",
			tree: base.with(files{"specs/.archive/local/a/b.md": spec("complete")}),
			want: []string{
				"local/a/b.md: .archive/local/a/b.md holds a spec at the same path; one path names one spec, so keep one of the two",
			},
		},
		{
			name: "an archive under an ordinary name is not read as live",
			tree: base.without("specs/.archive/local/old.md", "specs/.archive/local/old/k.md").with(files{
				"specs/done/local/old.md": spec("complete"),
				"specs/README.md": index("| 1 | [A](local/a.md) | draft | x |", "| 2 | [Z](cloud/z.md) | partial | x |",
					"| 3 | [Old](done/local/old.md) | shipped | x |"),
			}),
			cfg: func(c *config.Spec) { c.Archive.Dir = "done/" },
		},

		// depends_on.
		{
			name: "an edge resolves from the root, from the spec directory and into the archive",
			tree: base.with(files{
				"specs/top.md": spec("draft"),
				"specs/local/a.md": spec("draft", dependsOn(
					"specs/cloud/z.md", "cloud/z.md", "./specs/cloud/z.md", "top.md", // live
					"specs/local/old.md", "local/old.md", // archived, by its live path
					"specs/.archive/local/old/k.md", ".archive/local/old/k.md", // archived, where it is
					"specs/.archive/cloud/z.md", // live again, by the path it had in the archive
				)),
				"specs/.archive/local/old.md": spec("complete", dependsOn("specs/local/old/k.md")),
				"specs/README.md":             rows("| 4 | [Top](top.md) | draft | x |"),
			}),
		},
		{
			name: "an edge inside the tree that resolves to nothing",
			tree: base.with(files{
				"specs/local/a.md": spec("draft", dependsOn(
					"specs/local/gone.md", "cloud/gone.md", "gone.md", ".archive/gone.md", "specs/nowhere/gone.md", "specs/README.md")),
				"specs/.archive/local/old.md": spec("complete", dependsOn("specs/local/gone.md")),
			}),
			want: []string{
				".archive/local/old.md: depends_on specs/local/gone.md, which is not a spec in this tree",
				"local/a.md: depends_on .archive/gone.md, which is not a spec in this tree",
				"local/a.md: depends_on cloud/gone.md, which is not a spec in this tree",
				"local/a.md: depends_on gone.md, which is not a spec in this tree",
				"local/a.md: depends_on specs/README.md, which is not a spec in this tree",
				"local/a.md: depends_on specs/local/gone.md, which is not a spec in this tree",
				"local/a.md: depends_on specs/nowhere/gone.md, which is not a spec in this tree",
			},
		},
		{
			name: "an edge that leaves the tree is another repository's",
			tree: base.with(files{"specs/local/a.md": spec("draft", dependsOn(
				"../other/specs/local/gone.md", "specs/../../other/specs/gone.md", "other/specs/gone.md",
				"/abs/gone.md", "https://example.com/specs/gone.md"))}),
		},
		{
			name: "a folder only the archive has is one of the tree's",
			tree: base.with(files{
				"specs/.archive/base/f.md": spec("complete"),
				"specs/local/a.md":         spec("draft", dependsOn("base/f.md", "base/gone.md")),
				"specs/README.md":          rows("| 4 | [F](.archive/base/f.md) | shipped | x |"),
			}),
			want: []string{"local/a.md: depends_on base/gone.md, which is not a spec in this tree"},
		},

		// The graph.
		{
			name: "a cycle through edges written three ways",
			tree: base.with(files{
				"specs/local/a.md":            spec("draft", dependsOn("specs/cloud/z.md", "cloud/z.md")),
				"specs/cloud/z.md":            spec("partial", dependsOn("local/old.md")),
				"specs/.archive/local/old.md": spec("complete", dependsOn("specs/local/a.md")),
			}),
			want: []string{"dependency cycle: cloud/z.md -> local/old.md -> local/a.md -> cloud/z.md"},
		},
		{
			name: "a started spec whose dependency is open",
			tree: base,
			cfg:  func(c *config.Spec) { c.Started, c.Settled = []string{"draft"}, []string{"complete"} },
			want: []string{`local/a.md: status is draft while its dependency cloud/z.md is "partial"; work starts when what it depends on has closed`},
		},
		{
			name: "a started spec whose dependency has closed or is archived",
			tree: base.with(files{"specs/local/a.md": spec("draft", dependsOn("specs/cloud/z.md", "specs/local/old.md"))}),
			cfg:  func(c *config.Spec) { c.Started, c.Settled = []string{"draft"}, []string{"partial"} },
		},

		// Base names.
		{
			name: "numbers are read from base names and are unique across folders and the archive",
			tree: files{
				"specs/local/001-a.md":          spec("draft"),
				"specs/local/001-a/002-b.md":    spec("draft"),
				"specs/cloud/notes.md":          spec("draft"),
				"specs/.archive/cloud/002-c.md": spec("complete"),
				"specs/README.md":               index("| 1 | [A](local/001-a.md) | draft | x |", "| - | [N](cloud/notes.md) | draft | x |"),
			},
			cfg: func(c *config.Spec) { c.Numbered = true },
			want: []string{
				"cloud/notes.md: the file name carries no number; a numbered tree names its specs NNN-name.md",
				"number 002 is used by .archive/cloud/002-c.md, local/001-a/002-b.md; a number is a stable identifier and is never reused",
			},
		},
		{
			name: "a wikilink resolves by base name or path, across the archive",
			tree: base.with(files{"specs/local/a.md": spec("draft") + "[[c]] [[k]] [[local/a/b]] [[a/b]] [[gone]]\n"}),
			cfg:  func(c *config.Spec) { c.Wikilinks = true },
			want: []string{"local/a.md: [[a/b]] resolves to nothing", "local/a.md: [[gone]] resolves to nothing"},
		},
		{
			name: "a scoped id is held to the number in the base name",
			tree: files{
				"specs/local/001-a.md": spec("draft") + "| 001-D1 |\n| 002-D1 |\n",
				"specs/README.md":      index("| 1 | [A](local/001-a.md) | draft | x |"),
			},
			cfg:  func(c *config.Spec) { c.ScopedIDs = `\| (\d{3})-D\d+ \|` },
			want: []string{"local/001-a.md: id | 002-D1 | belongs to spec 002"},
		},

		// Rules that name a file.
		{
			name: "sections, with an exemption by path and by base name",
			tree: base,
			cfg: func(c *config.Spec) {
				c.RequireSection = []string{"Outcome"}
				c.SectionExempt = []string{"local/a/b.md", "c.md"}
			},
			want: []string{`cloud/z.md: no "Outcome" section`, `local/a.md: no "Outcome" section`},
		},
		{
			name: "a closed key",
			tree: base.with(files{"specs/local/a/b.md": spec("draft", "layer: attic")}),
			cfg:  func(c *config.Spec) { c.Vocabulary = map[string][]string{"layer": {"api"}} },
			want: []string{`local/a/b.md: layer "attic" is not one of api`},
		},
		{
			name: "a register named by its path",
			tree: base.with(files{
				"specs/cloud/z.md":   spec("partial") + "| C1 |\n",
				"specs/local/a/b.md": spec("draft") + "see C1 and C2\n",
			}),
			cfg: func(c *config.Spec) {
				c.Register = config.Register{File: "cloud/z.md", Define: `\| (C\d+) \|`, Cite: `(C\d+)`}
			},
			want: []string{"local/a/b.md cites register row C2, which cloud/z.md does not have"},
		},
		{
			name: "a status linked from a file in another folder",
			tree: base.with(files{"specs/cloud/z.md": spec("partial") + "[A](../local/a.md) [B](b.md)\n"}),
			cfg:  func(c *config.Spec) { c.StatusLinkedFrom = map[string]string{"draft": "cloud/z.md"} },
			want: []string{
				"local/a/b.md: status is draft and cloud/z.md does not link it",
				"local/a/b/c.md: status is draft and cloud/z.md does not link it",
			},
		},

		// The index.
		{
			name: "a row carries the status of its spec",
			tree: base.with(files{"specs/cloud/z.md": spec("draft")}),
			want: []string{`specs/README.md: row says cloud/z.md is "partial"; the spec says "draft"`},
		},
		{
			name: "a row for a child is held to its status though the parent has a row",
			tree: base.with(files{"specs/README.md": rows("| 4 | ↳ [B](./local/a/b.md) | partial | x |")}),
			want: []string{`specs/README.md: row says local/a/b.md is "partial"; the spec says "draft"`},
		},
		{
			name: "a row without its status cell",
			tree: base.with(files{"specs/README.md": rows("| 4 | [B](local/a/b.md) |")}),
			want: []string{"specs/README.md: the row for local/a/b.md has no status cell"},
		},
		{
			name: "a row resolves",
			tree: base.with(files{"specs/README.md": rows(
				"| 4 | [G](local/gone.md) | draft | x |", "| 5 | [G](nowhere/gone.md) | draft | x |",
				"| 6 | [G](.archive/local/gone.md) | shipped | x |")}),
			want: []string{
				"specs/README.md: row links to .archive/local/gone.md, which is not there",
				"specs/README.md: row links to local/gone.md, which is not a spec in the tree",
				"specs/README.md: row links to nowhere/gone.md, which is not a spec in the tree",
			},
		},
		{
			name: "a row that kept its link when the spec crossed the boundary",
			tree: base.with(files{"specs/README.md": index(
				"| 1 | [A](.archive/local/a.md) | draft | x |", "| 2 | [Z](cloud/z.md) | partial | x |",
				"| 3 | [Old](local/old.md) | shipped | x |")}),
			want: []string{
				"specs/README.md: row links to .archive/local/a.md, which has moved to local/a.md",
				"specs/README.md: row links to local/old.md, which has moved to .archive/local/old.md",
			},
		},
		{
			name: "a row out of the tree is left alone",
			tree: base.with(files{"specs/README.md": rows(
				"| 4 | [G](../docs/gone.md) | draft | x |", "| 5 | [G](https://example.com/gone.md) | draft | x |",
				"| 6 | [G](/specs/gone.md) | draft | x |")}),
		},
		{
			name: "a spec with neither a row nor a listed ancestor, on both sides",
			tree: base.with(files{
				"specs/cloud/y.md":              spec("draft"),
				"specs/cloud/y/x.md":            spec("draft"),
				"specs/.archive/cloud/v.md":     spec("complete"),
				"specs/.archive/cloud/y/w.md":   spec("complete"),
				"specs/.archive/local/a/b/d.md": spec("complete"), // under a live parent's row
			}),
			want: []string{
				"specs/README.md: .archive/cloud/v.md is not listed, and this index lists 1 other archived spec(s)",
				"specs/README.md: .archive/cloud/y/w.md is not listed, and this index lists 1 other archived spec(s)",
				"specs/README.md: cloud/y.md is not listed",
				"specs/README.md: cloud/y/x.md is not listed",
			},
		},
		{
			name: "an index of the live work is not asked for the archive",
			tree: base.with(files{"specs/README.md": index("| 1 | [A](local/a.md) | draft | x |", "| 2 | [Z](cloud/z.md) | partial | x |")}),
		},
		{
			name: "archived specs listed in a table with no status column",
			tree: base.with(files{
				"specs/.archive/local/p.md": spec("complete"),
				"specs/.archive/local/q.md": spec("complete"),
				"specs/README.md": rows("", "| Spec | Why |", "|---|---|",
					"| [P](.archive/local/p.md) | see [Q](.archive/local/q.md) |",
					"| the one in [Q](.archive/local/gone.md) | x |",
					"| Q | see [Q](.archive/local/q.md) |"),
			}),
			want: []string{
				"specs/README.md: .archive/local/q.md is not listed, and this index lists 1 other archived spec(s)",
				"specs/README.md: row links to .archive/local/gone.md, which is not there",
			},
		},
		{
			name: "such a table lists no live spec and does not claim the whole archive",
			tree: base.with(files{
				"specs/.archive/local/p.md": spec("complete"),
				"specs/README.md": index("| 1 | [A](local/a.md) | draft | x |") +
					"\n| Spec | Why |\n|---|---|\n| [Z](cloud/z.md) | x |\n| [P](.archive/local/p.md) | x |\n",
			}),
			want: []string{"specs/README.md: cloud/z.md is not listed"},
		},
		{
			name: "an index in another directory",
			// A spec at the index's own path, read from the spec directory, is
			// still a spec.
			tree: base.without("specs/README.md").with(files{"specs/docs/specs.md": spec("draft"), "docs/specs.md": index(
				"| 1 | [A](../specs/local/a.md) | draft | x |", "| 2 | [Z](../specs/cloud/z.md) | draft | x |",
				"| 3 | [D](local/a.md) | draft | x |")}),
			cfg: func(c *config.Spec) { c.Index = "docs/specs.md" },
			want: []string{
				"docs/specs.md: docs/specs.md is not listed",
				`docs/specs.md: row says cloud/z.md is "draft"; the spec says "partial"`,
			},
		},
		{
			name: "without an archive block, the archive is no part of the tree",
			tree: base.with(files{"specs/local/a.md": spec("draft", dependsOn("specs/.archive/local/old.md"))}),
			cfg:  func(c *config.Spec) { c.Archive = config.Archive{} },
			want: []string{
				"local/a.md: depends_on specs/.archive/local/old.md, which is not a spec in this tree",
				"specs/README.md: row links to .archive/local/old.md, which is not a spec in the tree",
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conf := nestedCfg()
			if c.cfg != nil {
				c.cfg(&conf)
			}
			out, err := run(t, conf, write(t, c.tree))
			if got := problems(out); !slices.Equal(got, c.want) {
				t.Fatalf("problems:\n  %s\nwant:\n  %s\nerror: %v",
					strings.Join(got, "\n  "), strings.Join(c.want, "\n  "), err)
			}
			if (err != nil) != (len(c.want) > 0) {
				t.Fatalf("error = %v with %d problem(s) wanted", err, len(c.want))
			}
		})
	}
}

// The spec directory may sit deeper than the root, or be the root itself.
func TestANestedTreeInAnotherDirectory(t *testing.T) {
	cases := []struct {
		dir   string
		tree  files
		index string
		want  []string
	}{
		{
			dir: "docs/specs", index: "docs/specs/README.md",
			tree: files{
				"docs/specs/local/a.md": spec("draft", dependsOn("docs/specs/local/b.md", "local/b.md", "docs/guide.md", "docs/specs/local/gone.md")),
				"docs/specs/local/b.md": spec("draft"),
				"docs/specs/README.md":  index("| 1 | [A](local/a.md) | draft | x |", "| 2 | [B](local/b.md) | draft | x |"),
			},
			want: []string{"local/a.md: depends_on docs/specs/local/gone.md, which is not a spec in this tree"},
		},
		{
			dir: ".", index: "README.md",
			tree: files{
				"local/a.md": spec("draft", dependsOn("local/b.md", "other/specs/gone.md", "local/gone.md")),
				"local/b.md": spec("draft"),
				"README.md":  index("| 1 | [A](local/a.md) | draft | x |", "| 2 | [B](local/b.md) | draft | x |", "| 3 | [O](../other/b.md) | draft | x |"),
			},
			want: []string{"local/a.md: depends_on local/gone.md, which is not a spec in this tree"},
		},
	}
	for _, c := range cases {
		t.Run(c.dir, func(t *testing.T) {
			conf := nestedCfg()
			conf.Dir, conf.Index = c.dir, c.index
			out, err := run(t, conf, write(t, c.tree))
			if got := problems(out); !slices.Equal(got, c.want) {
				t.Fatalf("problems %q, want %q (error %v)", got, c.want, err)
			}
		})
	}
}

func TestANestedPassCountsBothSides(t *testing.T) {
	out, err := run(t, nestedCfg(), write(t, nestedTree()))
	if err != nil || out != "4 specs consistent, 2 archived\n" {
		t.Fatalf("got %q, %v", out, err)
	}
}

// Nothing to lint fails either way, and a tree the gate was not told to read
// recursively is told the setting.
func TestATreeWithNothingToLint(t *testing.T) {
	const bare = "holds no specs; a lint that checks nothing reports green forever"
	const hint = "holds no specs of its own, and its subfolders hold 2; set spec.nested: true"
	cases := []struct {
		name   string
		nested bool
		tree   files
		want   string
	}{
		{"nested with only an archive", true, files{"specs/.archive/local/a.md": spec("complete")}, bare},
		{"nested with only the index", true, files{"specs/README.md": index()}, bare},
		{"nested with no directory", true, files{"x.md": ""}, bare},
		{"flat with specs in subfolders", false, files{
			"specs/README.md": index(), "specs/local/a.md": spec("draft"), "specs/cloud/x/b.md": spec("draft"),
			"specs/local/notes.md": "no frontmatter\n"}, hint},
		{"flat with only prose in subfolders", false, files{"specs/local/notes.md": "no frontmatter\n"}, bare},
		{"flat with only an archive", false, files{"specs/.archive/a.md": spec("complete")}, bare},
		{"flat with no directory", false, files{"x.md": ""}, bare},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conf := nestedCfg()
			conf.Nested = c.nested
			_, err := run(t, conf, write(t, c.tree))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want %q", err, c.want)
			}
		})
	}
}

// Without the setting, subfolders stay out of a tree that has specs of its
// own.
func TestAFlatTreeDoesNotReadItsSubfolders(t *testing.T) {
	root := write(t, files{
		"specs/001-a.md":   spec("draft"),
		"specs/local/x.md": "no frontmatter\n",
		"specs/README.md":  index("| 1 | [A](001-a.md) | draft | x |", "| 2 | [X](local/x.md) | complete | x |"),
	})
	out, err := run(t, archiveCfg(), root)
	if err != nil || out != "1 specs consistent\n" {
		t.Fatalf("got %q, %v", out, err)
	}
}

func TestANestedTreeStopsAtALiveFileItCannotRead(t *testing.T) {
	_, err := run(t, nestedCfg(), write(t, nestedTree().with(files{"specs/local/README.md": "# Notes\n"})))
	if err == nil || !strings.Contains(err.Error(), "local/README.md: no frontmatter") {
		t.Fatalf("got %v", err)
	}

	for _, side := range []string{"specs/local", "specs/.archive/local"} {
		root := write(t, nestedTree())
		dir := filepath.Join(root, filepath.FromSlash(side))
		if err := os.Chmod(dir, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
		if _, err := os.ReadDir(dir); err == nil {
			t.Skip("this user reads every directory")
		}
		if _, err := run(t, nestedCfg(), root); err == nil {
			t.Errorf("a folder that cannot be read must fail: %s", side)
		}
	}
}
