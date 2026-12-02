// SPDX-License-Identifier: MIT
// Copyright (c) 2026 EUROPESIP

package controller

import (
	"archive/tar"
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	dxv1 "github.com/europesip/dx-delivery-operator/api/v1alpha1"
	"github.com/europesip/dx-delivery-operator/internal/wcmexport"
)

// Issue #87: the folders of the DXConnect archive keep the upper-case and accented letters of the library titles
// ("Web Content" -> web-content, it was "-eb-ontent"), one folder per library.
func TestDXConnectTarFolders(t *testing.T) {
	work := t.TempDir()
	zp := filepath.Join(work, "in.zip")
	f, err := os.Create(zp)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range map[string]string{
		"554ee7f5/423dc4e4/aaaa1111.node":        libraryNode(1, "Web Content"),
		"554ee7f5/423dc4e4/aaaa1111/home/c.node": "<x/>",
		"554ee7f5/423dc4e4/bbbb2222.node":        libraryNode(2, "Intranet ÓRBITA"),
	} {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(body))
	}
	_ = zw.Close()
	_ = f.Close()
	in := filepath.Join(work, "in")
	if err := extractZip(zp, in); err != nil {
		t.Fatal(err)
	}
	exp, err := wcmexport.Open(in)
	if err != nil || len(exp.Libraries) != 2 {
		t.Fatalf("export %v %v", exp, err)
	}
	out, err := dxConnectTar(exp, exp.Libraries, work)
	if err != nil {
		t.Fatal(err)
	}
	tf, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer tf.Close() //nolint:errcheck
	tr := tar.NewReader(tf)
	folders := map[string]bool{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		parts := strings.Split(strings.TrimPrefix(filepath.ToSlash(h.Name), "./"), "/")
		if len(parts) >= 2 && strings.HasPrefix(parts[0], "WCM_Library-") && parts[1] != "" {
			folders[parts[1]] = true
		}
	}
	var got []string
	for k := range folders {
		got = append(got, k)
	}
	sort.Strings(got)
	if strings.Join(got, ",") != "intranet-orbita,web-content" {
		t.Errorf("library folders %v, want intranet-orbita, web-content", got)
	}
}

func extractZip(zp, dir string) error {
	r, err := zip.OpenReader(zp)
	if err != nil {
		return err
	}
	defer r.Close() //nolint:errcheck
	for _, f := range r.File {
		p := filepath.Join(dir, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		b, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			return err
		}
		if err := os.WriteFile(p, b, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// Issue #87: theme files are named with the transliterated slug, and DXTheme finds the WebDAV zip of a bundle under
// the new name and under the names of the old rule (bundles already in registries).
func TestThemeFileNames(t *testing.T) {
	for in, want := range map[string]string{
		"custom.portal.theme.Intranet ÓRBITA": "intranet-orbita",
		"custom.portal.theme.Web Content":     "web-content",
		"Ñandú Café":                          "nandu-cafe",
		"custom.portal.theme.orbita-theme":    "orbita-theme",
		"  custom.portal.theme.EuropeSip  ":   "europesip",
	} {
		if got := themeSlug(in); got != want {
			t.Errorf("themeSlug(%q) = %q, want %q", in, got, want)
		}
	}
	steps := themeSteps([]dxv1.DXExportedTheme{{UniqueName: "custom.portal.theme.Intranet ÓRBITA", Folder: "orbita"}})
	if len(steps) != 1 || steps[0].File != "themes/theme-intranet-orbita.xml" || !strings.Contains(steps[0].Compose, "themes/theme-intranet-orbita-webdav.zip") {
		t.Errorf("theme steps %+v", steps)
	}

	bundle := func(files ...string) string {
		d := t.TempDir()
		_ = os.MkdirAll(filepath.Join(d, "themes"), 0o755)
		for _, f := range files {
			_ = os.WriteFile(filepath.Join(d, "themes", f), []byte("zip"), 0o600)
		}
		return d
	}
	other := "theme-other-webdav.zip"
	for _, c := range []struct{ uniqueName, file string }{
		{"custom.portal.theme.Intranet ÓRBITA", "theme-intranet-orbita-webdav.zip"}, // new name
		{"custom.portal.theme.Intranet ÓRBITA", "theme-intranet-rbita-webdav.zip"},  // old rule (operator and Studio <= 0.4.2)
		{"custom.portal.theme.Ñandú Café!", "theme--and-caf--webdav.zip"},           // old operator rule, dashes not trimmed
		{"custom.portal.theme.Ñandú Café!", "theme-and-caf-webdav.zip"},             // old Studio rule, trimmed
		{"custom.portal.theme.orbita", "theme-orbita-webdav.zip"},                   // ASCII: one name for all rules
	} {
		d := bundle(c.file, other)
		if got := webdavZip(d, c.uniqueName); filepath.Base(got) != c.file {
			t.Errorf("webdavZip(%q) with %s = %q", c.uniqueName, c.file, got)
		}
	}
	// the new name wins over an old one when a bundle has both
	d := bundle("theme-intranet-rbita-webdav.zip", "theme-intranet-orbita-webdav.zip")
	if got := filepath.Base(webdavZip(d, "custom.portal.theme.Intranet ÓRBITA")); got != "theme-intranet-orbita-webdav.zip" {
		t.Errorf("webdavZip with both names = %q", got)
	}
	if got := webdavZip(bundle("theme-a-webdav.zip", "theme-b-webdav.zip"), "custom.portal.theme.c"); got != "" {
		t.Errorf("webdavZip of a missing theme = %q", got)
	}
}
