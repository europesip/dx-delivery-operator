<!-- SPDX-License-Identifier: MIT -->
<!-- Copyright (c) 2026 EUROPESIP -->
# Security policy

[English](#reporting-a-vulnerability) · [Español](#español)

## Reporting a vulnerability

Please **do not open a public issue** for a security problem. Report it privately, in one of these two ways:

- **GitHub private vulnerability reporting**: *Security* tab of this repository → *Report a vulnerability*
  (a private security advisory that only the maintainers see).
- **E-mail**: [info@europesip.com](mailto:info@europesip.com), with "DX Delivery Operator security" in the subject.

Include the operator version (chart or image tag), how it is installed (Helm or OLM), the platform, the steps to
reproduce and the impact you see. **Never send real credentials, tokens, keys or licence data**; replace them with
`***`.

We aim to acknowledge reports within 5 working days, keep you informed while we work on a fix, and credit you in the
release notes if you wish. Please give us reasonable time to publish a fixed version before any public disclosure.

## Supported versions

Security fixes go into the **latest released version** (see [CHANGELOG.md](CHANGELOG.md)); upgrade to it to get
them. Older versions do not get backports.

## Scope

This policy covers the code of this repository: the operator, its Helm chart, the OLM bundle and the samples.
Problems in HCL DX Compose or in HCL DXClient (included in the operator image) belong to HCL: report them to
[HCL Support](https://support.hcl-software.com/). If you are not sure, report it to us and we will route it.

How the operator handles credentials and which Kubernetes permissions it uses:
[README, Security](README.md#security).

## Español

**No abras una issue pública** para un problema de seguridad. Comunícalo en privado: en la pestaña *Security* de
este repositorio → *Report a vulnerability* (un aviso de seguridad privado que solo ven los responsables), o por
correo a [info@europesip.com](mailto:info@europesip.com) con "DX Delivery Operator security" en el asunto. Indica la
versión del operador, cómo está instalado (Helm u OLM), la plataforma, los pasos para reproducirlo y el impacto,
**sin credenciales reales** (sustitúyelas por `***`). Intentamos responder en 5 días laborables y las
correcciones van en la última versión publicada. Los problemas de HCL DX Compose o de HCL DXClient son de HCL
([soporte de HCL](https://support.hcl-software.com/)).
