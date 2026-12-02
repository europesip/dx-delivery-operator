// SPDX-License-Identifier: MIT
// Copyright (c) 2026 EUROPESIP

// Package names builds file and folder names from human titles of DX (library titles, theme unique names).
//
// TWIN: DX Transfer Studio has the same code in internal/engine/slug.go (and web/src/slug.js). The mapping, the rules
// and testdata/slug-vectors.json must stay identical in both products, since the files one writes are read by the
// other (issue #87, Studio issue #12). Change both together.
package names

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var unsafeChars = regexp.MustCompile(`[^a-z0-9-]+`)

// foldExtra maps the lower-case letters that have no Unicode decomposition to ASCII (NFKD + dropping the combining
// marks handles á, ñ, ü, ç, å and the rest).
var foldExtra = strings.NewReplacer(
	"ß", "ss", "ẞ", "ss", "æ", "ae", "œ", "oe", "ø", "o", "đ", "d", "ð", "d", "ł", "l", "þ", "th", "ı", "i",
	"ħ", "h", "ŧ", "t", "ŋ", "n", "ĸ", "k", "ſ", "s",
)

// Fold transliterates a text to ASCII where it can: "Intranet ÓRBITA" -> "intranet orbita", "Straße" -> "strasse".
// The result is lower case; characters without an ASCII equivalent are kept (Slug turns them into dashes).
func Fold(s string) string {
	s = foldExtra.Replace(strings.ToLower(s))
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range norm.NFKD.String(s) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(r)
		}
	}
	return strings.ToLower(b.String())
}

// Slug of a title for files and folders: transliterated to ASCII, lower case, every run of other characters turned
// into one dash, no dash at the ends. "Web Content" -> "web-content", "Intranet ÓRBITA" -> "intranet-orbita". It is
// "" when nothing is left (only symbols, or a script without an ASCII equivalent): callers use their own fallback.
func Slug(s string) string {
	return strings.Trim(unsafeChars.ReplaceAllString(Fold(strings.TrimSpace(s)), "-"), "-")
}

// LibraryFolders names the folders of WCM libraries in a DXConnect archive (WCM_Library-<time>/<folder>/<JCR
// export>), in the order of titles: the Slug of the title, "library-<n>" (n from 1) when the slug is empty, and a
// "-2", "-3"... suffix when two titles give the same folder, so two libraries never share one. No rule for these
// folder names is documented by HCL (DXClient wcm-library-import uploads the archive as it is, and the operator reads
// DXConnect exports without looking at them): the folder only has to be a safe path segment, one per library.
func LibraryFolders(titles []string) []string {
	out := make([]string, len(titles))
	used := map[string]bool{}
	for i, t := range titles {
		base := Slug(t)
		if base == "" {
			base = fmt.Sprintf("library-%d", i+1)
		}
		name := base
		for n := 2; used[name]; n++ {
			name = fmt.Sprintf("%s-%d", base, n)
		}
		used[name] = true
		out[i] = name
	}
	return out
}
