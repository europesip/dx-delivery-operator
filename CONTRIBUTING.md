<!-- SPDX-License-Identifier: MIT -->
<!-- Copyright (c) 2026 EUROPESIP -->
# Contributing to DX Delivery Operator

[English](#how-to-contribute) · [Español](#español)

Thanks for your interest. Questions, feedback, bug reports, documentation fixes and code are all welcome.

## How to contribute

1. **Open an issue first** (blank issues are disabled), with the form that fits:
   *Question / feedback*, *Bug*, *Enhancement (spec)* or *Tech debt*. An enhancement is written as a short spec with
   acceptance criteria; for changes with an effort of 5 or more the spec also goes into the repository as
   `docs/specs/<issue>-<short-name>.md` (from [docs/specs/TEMPLATE.md](docs/specs/TEMPLATE.md)) and is reviewed
   before the implementation. The whole process: [How we work](docs/workflow.md).
2. **Create a branch** `<issue>-<short-name>` and open a pull request with `Closes #<issue>`; the template asks for
   the acceptance criteria and how it was tested.
3. Never commit credentials, tokens, kubeconfigs, keys, licence data or internal host names: use `example.com` in
   docs and samples. Security problems are reported privately: [SECURITY.md](SECURITY.md).

## Build and test

Requirements: Go (the version in [go.mod](go.mod)), Helm 3.8+, Python 3 with PyYAML (OLM bundle), `make`.
These are the checks of CI ([.github/workflows/ci.yml](.github/workflows/ci.yml)); run them before pushing:

```bash
make manifests generate && ./hack/sync-chart.sh && git diff --exit-code -- api config charts
go vet ./...
go test ./internal/... -count=1
helm lint charts/dx-delivery-operator --set dxclient.acceptLicense=true
make bundle && git diff --exit-code -- bundle
```

Run the operator locally against the current cluster: see [Development in the README](README.md#development).

Generated files are never edited by hand: `api/v1alpha1/zz_generated.deepcopy.go` (`make generate`),
`config/crd/bases/` and `config/rbac/role.yaml` (`make manifests`), `charts/dx-delivery-operator/crds/` and
`files/rules.yaml` (`./hack/sync-chart.sh`), `bundle/<version>/` (`make bundle`) and `docs/reference.md`
(`python3 hack/gen-reference.py`).

## Documentation

- Every change in **English and Spanish**: `docs/<page>.md` and `docs/<page>.es.md`, `README.md` and
  `README.es.md`, `CHANGELOG.md` and `CHANGELOG.es.md`.
- New pages go into the `nav` of [mkdocs.yml](mkdocs.yml) (the docs are also published as TechDocs). Check them
  with `pip install mkdocs-techdocs-core==1.7.1 && mkdocs build --strict`.
- A new feature also gets its API reference, a sample under `samples/` and its docs.

## Licence and naming

By contributing you agree that your contribution is licensed under the [MIT License](LICENSE) of this repository.
New source files carry the header `SPDX-License-Identifier: MIT` and `Copyright (c) 2026 EUROPESIP`. The product is
"DX Delivery Operator, by EUROPESIP": it is not an HCL product, and our product names never include "HCL" (HCL
products are referred to by their own names). More in [AGENTS.md](AGENTS.md).

## Español

Gracias por tu interés: preguntas, comentarios, errores, mejoras de la documentación y código son bienvenidos.
**Abre primero una issue** con el formulario que corresponda (*Question / feedback*, *Bug*, *Enhancement (spec)*,
*Tech debt*); las mejoras se escriben como una especificación corta con criterios de aceptación, y las de esfuerzo 5
o más también como `docs/specs/<issue>-<nombre>.md`. Después, una rama `<issue>-<nombre>` y un pull request con
`Closes #<issue>`. Antes de subir, ejecuta las comprobaciones de CI de arriba. Toda la documentación va en inglés y
en español (`*.md` y `*.es.md`) y las páginas nuevas en el `nav` de `mkdocs.yml`. El proceso completo:
[Cómo trabajamos](docs/workflow.es.md). Los problemas de seguridad se comunican en privado: [SECURITY.md](SECURITY.md).
