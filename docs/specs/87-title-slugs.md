# Names from DX titles keep their letters (one slug helper, twin of DX Transfer Studio)

Issue: #87 · Status: Implemented · Release: next · Twin: DX Transfer Studio issue #12

## Summary
File and folder names built from human titles of DX lost letters: the DXConnect library folder replaced
`[^a-z0-9-]+` before lowercasing (*Web Content* → `-eb-ontent`), and theme files dropped accented letters
(*Intranet ÓRBITA* → `intranet-rbita`). Both now use one slug rule, identical to DX Transfer Studio's.

## Current behaviour
- `dxConnectTar` (`internal/controller/wcmexport_shared.go`): `strings.ToLower(unsafeChars.ReplaceAllString(title, "-"))`.
- `DXExport` theme files (`internal/controller/dxexport_controller.go`) and the `DXTheme` lookup `webdavZip`
  (`internal/controller/dxtheme_controller.go`): lower case, then `[^a-z0-9-]+` → `-`, dashes at the ends kept.

## Specification
- `internal/names.Slug`: lower case, Unicode NFKD without combining marks, plus ß → ss, æ → ae, œ → oe, ø → o,
  đ/ð → d, ł → l, þ → th, ı → i, ħ → h, ŧ → t, ŋ → n, ĸ → k, ſ → s; every run of other characters → one dash; no dash
  at the ends; "" when nothing is left. ASCII names give the old (trimmed) result.
- `names.LibraryFolders`: `Slug` of each title, `library-<n>` when empty, `-2`, `-3`… on collisions.
- Theme files: `themes/theme-<Slug(unique name without custom.portal.theme.)>.xml` / `-webdav.zip`.
- `DXTheme`: looks for the new name first, then the old operator name (dashes kept), then the old Studio name
  (trimmed).
- `internal/names/testdata/slug-vectors.json` is byte-identical to `internal/engine/testdata/slug-vectors.json` of DX
  Transfer Studio.

## Acceptance criteria
- [x] Vectors: *Web Content* → `web-content`, *Intranet ÓRBITA* → `intranet-orbita`, *Ñandú Café* → `nandu-cafe`,
  *Straße* → `strasse`; ASCII unchanged; empty / symbol-only → "".
- [x] The DXConnect archive has `WCM_Library-<time>/web-content/` and `/intranet-orbita/`.
- [x] `DXTheme` finds the zip under the new name and under both old names; the new one wins when both exist.

## Out of scope
Names from `metadata.name` (already lower-case ASCII by Kubernetes rules).
