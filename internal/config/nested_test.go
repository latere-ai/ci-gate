// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: MIT

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNestedIsOffUntilSet(t *testing.T) {
	for body, want := range map[string]bool{"spec:\n  nested: true\n": true, "spec:\n  numbered: true\n": false} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".lateregate.yaml"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		c, err := Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if c.Spec.Nested != want {
			t.Errorf("nested = %v after %q", c.Spec.Nested, body)
		}
	}
}

// A bare name is every file of that name; a path is one file.
func TestAFileListNamesABaseNameOrAPath(t *testing.T) {
	list := []string{"NOTES.md", "local/a.md"}
	s := Spec{Exclude: list, SectionExempt: list}
	for name, want := range map[string]bool{
		"NOTES.md": true, "local/NOTES.md": true, "local/a.md": true,
		"a.md": false, "cloud/a.md": false, "cloud/local/a.md": false,
	} {
		if s.IsExcluded(name) != want || s.IsSectionExempt(name) != want {
			t.Errorf("%s: excluded %v, exempt %v, want %v", name, s.IsExcluded(name), s.IsSectionExempt(name), want)
		}
	}
}
