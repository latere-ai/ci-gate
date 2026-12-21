// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: MIT

package gates

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOutsideTree(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/m\n")
	write("m.go", "package m\n")
	write("plain/p.go", "package plain\n")
	write("tests/p_test.go", "package tests\n")
	write("empty/README.md", "no Go here\n")
	write("a/testdata/gen/main.go", "package main\n")
	write("ignored/main.go", "//go:build ignore\n\npackage main\n")
	write("a/nested/go.mod", "module example.com/nested\n")
	write("a/nested/n.go", "package nested\n")
	write("a/nested/deep/d.go", "package deep\n")
	for dir, want := range map[string]bool{
		".": false, "plain": false, "tests": false, "empty": false, "a": false, "gone": false,
		"a/testdata/gen": true, "ignored": true, "a/nested": true, "a/nested/deep": true,
	} {
		if got := OutsideTree(root, dir); got != want {
			t.Errorf("OutsideTree(%q) = %v, want %v", dir, got, want)
		}
	}
	for dir, want := range map[string]string{".": "", "a": "", "a/nested": "a/nested", "a/nested/deep": "a/nested"} {
		if got := NestedModule(root, dir); got != want {
			t.Errorf("NestedModule(%q) = %q, want %q", dir, got, want)
		}
	}
}
