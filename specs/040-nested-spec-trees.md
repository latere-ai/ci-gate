---
title: Lint a spec tree that keeps its specs in subfolders
status: complete
depends_on:
  - 001-gate-principles.md
  - 007-archive-placement.md
affects:
  - internal/config/
  - internal/speclint/
  - docs/configuration.md
  - docs/gates.md
effort: medium
created: 2026-12-24
updated: 2026-12-24
author: changkun
dispatched_task_id: null
---

# Lint a spec tree that keeps its specs in subfolders

## The problem

`spec-lint` reads the files directly in `spec.dir` and one flat archive. A
repository that sorts its specs into folders by track, and puts the parts of
a large spec in a folder beside it, has no file at the top level, so the gate
fails with "holds no specs". Such a repository can only waive the gate, and
its index and dependency edges are then checked by nobody.

The tree looks like this:

```
specs/
  README.md                 the index
  cloud/platform.md         a spec
  cloud/platform/store.md   a child of platform.md
  local/terminal.md
  .archive/
    local/sessions.md       was specs/local/sessions.md
```

## The rule

`spec.nested: true` makes the gate read the spec directory and the archive
recursively. It is off by default, and without it the gate reads what
[[007-archive-placement]] describes.

**A spec is named by its path.** The name is the slash path below `spec.dir`,
on every operating system. An archived spec's name is its path below the
archive. That is the path it had when it was live, so a spec keeps its name
when it is archived. Reports put the archive directory in front of the name
of an archived spec, to say where the file is, except in a dependency cycle,
which is written in names alone. The same name on both sides is
a problem, because every reference to it would have two targets.

**What is read.** Every `.md` file, except the index, the names in
`spec.exclude`, and anything in a directory whose name starts with a dot. The
archive is read as the archive only, and only when `spec.archive` names it:
without that block it is no part of the tree, and a row or an edge from the
repository root that points into it is a problem. The index is one file, so a `README.md`
in a subfolder is read as a spec unless it is excluded. An entry of
`spec.exclude` or `spec.section_exempt` that is a bare name covers that name
in every folder, and one that is a path below `spec.dir` covers one file.

**Edges.** A `depends_on` edge may be written from the repository root
(`specs/local/terminal.md`), from the spec directory (`local/terminal.md`) or
into the archive (`specs/.archive/local/sessions.md`). It resolves by name, on
either side of the archive boundary, so archiving a spec breaks no edge.

| Edge | Result |
|---|---|
| resolves to a spec | used by the cycle and readiness rules |
| starts with `spec.dir` or the archive, and resolves to nothing | a problem |
| a bare file name that resolves to nothing | a problem |
| its first folder is one this tree has, and it resolves to nothing | a problem |
| starts with `..`, or its first folder is not in this tree | another repository's, left alone |

An edge from the repository root is the form in which every typing mistake is
found. In an edge from the spec directory, a mistake in the first folder looks
like another repository.

An archived dependency never blocks a started spec: the placement rule already
holds it to a status that means the work is over.

**Base names.** `numbered` and `scoped_ids` read the number from the base name,
and a number is unique across all folders and the archive. A wikilink resolves
by base name or by the spec's full name. `register.file` and
`status_linked_from` name a file by its path, and a link that
`status_linked_from` asks for is relative to the file that holds it.

**The index.** A link in it is relative to the index file.

- A row for a live spec carries that spec's status, compared as in a flat
  tree.
- A row that points inside the tree resolves to a file that is there. A row
  that still has the link from before its spec was archived, or was taken back
  out, is reported with the new place.
- A spec is listed when it has a row, or when a spec it sits under has one:
  `x.md` for `x/y.md` and for `x/y/z.md`. A reader who opens the parent finds
  the children. The parent may be on either side of the archive boundary. A
  child with a row of its own is still held to its status.
- An index with a row into the archive in a table with a Status column covers
  the whole archive, and every archived spec has to be listed.
- An archived spec is also listed by a table with a Spec column and no Status
  column, when the link is in the Spec column. The status cell of a row into
  the archive is not compared with anything, so a table of finished specs can
  leave the column out. Such a table does not make the index cover the
  archive, because a table that only mentions a spec has the same shape.

**An empty tree.** A nested tree with no live spec fails, by
[[001-gate-principles]] D4. When `spec.nested` is off, the top level holds no
spec and the subfolders do, the error gives their number and names the
setting.

## What stays outside

The `words` gate's `spec_overview` reads the specs directly in `spec.dir`,
whatever `spec.nested` says.

A live file with no frontmatter stops the run with its name, in a nested tree
as in a flat one. An archived one is a problem beside the others.

## Acceptance

1. Without `spec.nested`, every result on a tree with specs at its top level
   is what it was, and the tests for flat trees pass as they are.
2. A spec in a subfolder is held to the same rules as one at the top, on both
   sides of the archive boundary, and is reported by its path.
3. The three ways to write an edge resolve to one spec, and a cycle through
   edges written in different ways is found.
4. An edge inside the tree that resolves to nothing fails; one that leaves the
   tree is not reported.
5. A row with the wrong status, a row that resolves to nothing, and a spec
   with neither a row nor a listed ancestor each fail.
6. The same path on both sides of the archive boundary fails.
7. A nested tree with no live spec fails, and a tree with specs only in
   subfolders and `spec.nested` off fails with an error that names the setting.
