# Code signing policy

Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by [SignPath Foundation](https://signpath.org/).

## What is signed

Only `CodeCraft-III-setup.exe`, built by GitHub Actions (`.github/workflows/compilar.yml`) on GitHub-hosted runners from the source code in this repository. Nothing else is signed: no third-party binaries and nothing built outside that workflow.

## Team and roles

| Role | Members |
| --- | --- |
| Authors / committers | [Felipe Mellado Iturriaga](https://github.com/FMelladoIturriaga) |
| Reviewers | [Felipe Mellado Iturriaga](https://github.com/FMelladoIturriaga) |
| Approvers (each release is approved by hand in SignPath) | [Felipe Mellado Iturriaga](https://github.com/FMelladoIturriaga) |

All members use multi-factor authentication on GitHub and SignPath.

## Privacy

This program does not collect or send personal data. See [PRIVACY.md](PRIVACY.md) for the network connections it makes and why.

---

**Resumen en español:** el instalador se firma gratis con SignPath.io y un certificado de SignPath Foundation. Solo se firma `CodeCraft-III-setup.exe`, compilado por GitHub Actions desde este repositorio, y cada versión se aprueba a mano.
