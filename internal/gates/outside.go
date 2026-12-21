// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: MIT

package gates

import (
	"errors"
	"go/build"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// OutsideTree reports whether dir, a slash path relative to root, holds Go
// files that ./... at root does not reach, which is what the full gates
// read. A git hook that names packages by the files of a commit or a push
// leaves such a directory out: it must not hold a file to more than the full
// gates do, and the go command refuses the last two kinds when they are
// named. They are:
//
//   - a package under testdata;
//   - a package of a nested module, such as an example with dependencies of
//     its own;
//   - a directory whose Go files no build on this host compiles, such as a
//     program tagged //go:build ignore and run as go run file.go.
func OutsideTree(root, dir string) bool {
	return slices.Contains(strings.Split(dir, "/"), "testdata") ||
		NestedModule(root, dir) != "" || onlyExcludedFiles(root, dir)
}

// NestedModule is the directory of the module that holds dir, a slash path
// relative to root: the nearest directory from dir up with a go.mod of its
// own, or "" when dir belongs to the root module.
func NestedModule(root, dir string) string {
	for dir != "." && dir != "" && dir != "/" {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(dir), "go.mod")); err == nil {
			return dir
		}
		dir = path.Dir(dir)
	}
	return ""
}

// onlyExcludedFiles reports whether dir, a slash path relative to root,
// holds Go files and every one of them, tests included, is excluded from a
// build on this host by its constraints or its name. A directory that does
// not exist, or holds no Go file at all, is not one.
func onlyExcludedFiles(root, dir string) bool {
	p, err := build.ImportDir(filepath.Join(root, filepath.FromSlash(dir)), 0)
	var none *build.NoGoError
	return errors.As(err, &none) && p != nil && len(p.IgnoredGoFiles) > 0
}
