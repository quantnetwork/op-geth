# op-geth owner baseline · 2026-12-15

**Empty scope.** At 2026-12-15T16:41:16Z, HEAD and the upstream merge base were both `a160d1eac9d14b6f80dcfac94c6a48b5316ba8db`. The owner manifest was zero bytes and Git confirmed an empty diff. This baseline gives no assurance about upstream security.

| Repo | Group | Stack | Pin | Languages | Supplied size | Upstream | Status |
|---|---|---|---|---|---:|---|---|
| op-geth | viper | optimism | a160d1eac9d1 | Go/C/JavaScript | 231343 | ethereum-optimism/op-geth | ok |

## Scope and coverage

- Include only Quant changes listed in `_ref/QUANT-CHANGED-FILES-vs-upstream.txt` relative to the merge base. No paths qualified.
- Exclude all unchanged paths as upstream, vendor and third-party trees as external code, generated files as derived output, and `_ref/` and this report as campaign material.
- [Matrix](matrix.md) groups each catalogue class once by primary tier for display. All 69 cells are inapplicable. Zero tool or model coverage, zero gaps. No targeted reads, Solidity checklist review or proof tests applied.
- [Findings](findings.md) include zero critical, high, medium, low and informational entries. No raw hits or false positives. [Chain analysis](chains.md) found no candidates.

## Offline checks

```sh
git branch --show-current
git rev-parse HEAD
date -u
wc -c _ref/QUANT-CHANGED-FILES-vs-upstream.txt
git diff --exit-code a160d1eac9d14b6f80dcfac94c6a48b5316ba8db HEAD
which osv-scanner govulncheck slither semgrep gosec bandit eslint zizmor checkov trivy gitleaks echidna
osv-scanner --version
trivy --version
gitleaks version
/Library/Frameworks/Python.framework/Versions/3.10/bin/python3.10 -c 'import importlib.metadata as m;print(m.version("semgrep"))'
ls -d /opt/homebrew/Cellar/checkov/*
```

## Scanners not run

| Installed tool | Reason |
|---|---|
| Semgrep 1.145.0 | No changed source for local rules |
| Gitleaks 8.30.1 | Empty commit range for redacted detection |
| OSV-Scanner 2.6.0 | No changed dependency inputs. Offline DB availability unverified |
| Trivy 0.75.0 fs and config | No filesystem or configuration targets. Local DB dated 2026-12-14 |
| Checkov 3.4.14 (Homebrew directory) | No changed infrastructure |

PATH lacked govulncheck, Slither, gosec, Bandit, ESLint, zizmor and Echidna. ESLint plugins were not evaluated. No scanner received the upstream tree as a fallback.
