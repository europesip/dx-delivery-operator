// SPDX-License-Identifier: MIT
// Copyright (c) 2026 EUROPESIP

package names

import (
	"encoding/json"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// vectors are shared with DX Transfer Studio (internal/engine/testdata/slug-vectors.json): the same file in both.
type vectors struct {
	Slug           [][2]string   `json:"slug"`
	ASCIIUnchanged []string      `json:"asciiUnchanged"`
	Empty          []string      `json:"empty"`
	LibraryFolders [][2][]string `json:"libraryFolders"`
}

func load(t *testing.T) vectors {
	t.Helper()
	b, err := os.ReadFile("testdata/slug-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var v vectors
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Slug) == 0 || len(v.LibraryFolders) == 0 {
		t.Fatal("no vectors")
	}
	return v
}

func TestSlugVectors(t *testing.T) {
	for _, c := range load(t).Slug {
		if got := Slug(c[0]); got != c[1] {
			t.Errorf("Slug(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// Names that were already ASCII keep the slug of the old rule (lower case, [^a-z0-9-]+ -> "-", trimmed).
func TestSlugASCIIUnchanged(t *testing.T) {
	old := func(s string) string {
		return strings.Trim(unsafeChars.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "-"), "-")
	}
	for _, s := range load(t).ASCIIUnchanged {
		if Slug(s) != old(s) {
			t.Errorf("Slug(%q) = %q, the ASCII rule gave %q", s, Slug(s), old(s))
		}
	}
}

func TestSlugEmpty(t *testing.T) {
	for _, s := range load(t).Empty {
		if got := Slug(s); got != "" {
			t.Errorf("Slug(%q) = %q, want empty", s, got)
		}
	}
}

func TestSlugIsSafe(t *testing.T) {
	safe := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	for _, s := range []string{"Web Content", "Intranet ÓRBITA", "Ñandú Café", "Straße", "x́y", "Ǆemal Ǉubljana", "ⅫIV"} {
		if got := Slug(s); !safe.MatchString(got) {
			t.Errorf("Slug(%q) = %q is not a safe slug", s, got)
		}
	}
}

func TestLibraryFolders(t *testing.T) {
	for _, c := range load(t).LibraryFolders {
		if got := LibraryFolders(c[0]); !reflect.DeepEqual(got, c[1]) {
			t.Errorf("LibraryFolders(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}
