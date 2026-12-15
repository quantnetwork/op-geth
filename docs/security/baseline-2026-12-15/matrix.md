# Attack-surface matrix

Each – means not applicable. HEAD equals upstream, so no tier contains a changed path. Tool names show design coverage from `tools.json` only.

## on-chain

| Class | op-geth (Quant delta) | Catalogue mapping |
|---|:---:|---|
| MCL28 Signed message binding | – | semgrep, defi-checklist, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL29 Raw signing keys | – | semgrep, gitleaks, trufflehog, ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL30 Key separation | – | semgrep, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL31 Signing authority | – | semgrep, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL46 Precision and rounding | – | semgrep, slither, aderyn, forge, defi-checklist, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, medusa, echidna |
| MCL49 Transaction policy enforcement | – | slither, aderyn, forge, defi-checklist, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |

## backend

| Class | op-geth (Quant delta) | Catalogue mapping |
|---|:---:|---|
| MCL01 Object ownership (IDOR/BOLA) | – | semgrep, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL02 Function permissions | – | semgrep, slither, aderyn, forge, defi-checklist, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL03 Field permissions | – | semgrep, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, external-scanner |
| MCL04 Surface inventory drift | – | semgrep, spectral, route-diff, static-inventory, schemathesis, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, oasdiff |
| MCL05 Upstream response trust | – | semgrep, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL07 Fail-open error handling | – | semgrep, ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL08 Token validation (JWT) | – | semgrep, spectral, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL09 API credential lifecycle | – | semgrep, codeql, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL10 Delegated service authority | – | semgrep, ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL11 Role scope | – | ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL12 Session state and lifetime | – | ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL13 Alternate authentication paths | – | semgrep, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL14 Credential guessing controls | – | spectral, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL15 Query operator injection | – | semgrep, codeql, opengrep, ai-a, ai-b, additional-ai, adjudicator, manual, external-scanner, njsscan |
| MCL17 Regular expression complexity | – | semgrep, codeql, eslint, ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL18 Command and argument injection | – | semgrep, codeql, eslint, bandit, gosec, opengrep, shellcheck, ai-a, ai-b, additional-ai, adjudicator, manual, njsscan |
| MCL19 Template and expression injection | – | codeql, ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL20 Ambiguous input parsing | – | semgrep, eslint, spectral, schemathesis, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, oasdiff |
| MCL22 Server-side request forgery (SSRF) | – | semgrep, codeql, bandit, gosec, opengrep, ai-a, ai-b, additional-ai, adjudicator, manual, external-scanner, njsscan |
| MCL23 Egress guard consistency | – | semgrep, codeql, ai-a, ai-b, additional-ai, adjudicator, manual, external-scanner |
| MCL24 Callback authenticity | – | semgrep, ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL25 Outbound credential scope | – | semgrep, codeql, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL26 Transport trust | – | bandit, gosec, checkov, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL32 Rotation and recovery | – | ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL37 Sensitive telemetry | – | semgrep, codeql, opengrep, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, external-scanner |
| MCL38 Public information exposure | – | ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL40 Personal data boundaries | – | ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL41 Value and intent binding | – | forge, defi-checklist, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, medusa, echidna |
| MCL42 Replay and idempotency | – | semgrep, forge, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, medusa, echidna |
| MCL43 Concurrent state changes (TOCTOU) | – | semgrep, slither, aderyn, forge, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, medusa, echidna |
| MCL44 Compliance enforcement | – | ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL45 Workflow state integrity | – | slither, aderyn, forge, defi-checklist, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, medusa, echidna |
| MCL65 Audit record integrity | – | checkov, prowler, cloud-inventory, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, external-scanner |
| MCL66 Rate limits | – | semgrep, codeql, terraform, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |

## frontend

| Class | op-geth (Quant delta) | Catalogue mapping |
|---|:---:|---|
| MCL16 Prototype pollution | – | codeql, eslint, ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL21 Stored content injection | – | codeql, ai-a, ai-b, additional-ai, adjudicator, manual |

## node/protocol

| Class | op-geth (Quant delta) | Catalogue mapping |
|---|:---:|---|
| MCL27 Cryptographic context and randomness | – | semgrep, bandit, gosec, ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL47 Contract and RPC identity | – | semgrep, slither, forge, defi-checklist, ai-a, ai-b, additional-ai, adjudicator, manual, cast |
| MCL48 Finality and reorganisations | – | semgrep, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, cast |
| MCL50 Transaction submission | – | semgrep, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL67 Resource bounds | – | semgrep, codeql, eslint, terraform, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL68 Worker recovery | – | semgrep, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL69 Economic resource limits | – | semgrep, ai-a, ai-b, additional-ai, adjudicator, manual |

## infra/CI

| Class | op-geth (Quant delta) | Catalogue mapping |
|---|:---:|---|
| MCL06 HTTP boundary settings | – | ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL33 Secrets in durable artefacts | – | bandit, gosec, opengrep, gitleaks, trufflehog, checkov, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, dockle |
| MCL34 Runtime secret exposure | – | semgrep, gitleaks, shellcheck, prowler, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL35 Configuration authority | – | semgrep, trivy-config, terraform, tflint, slither, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL36 Unsafe feature defaults | – | semgrep, trivy-config, terraform, tflint, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL39 Storage lifecycle | – | checkov, prowler, cloud-inventory, ai-a, ai-b, additional-ai, adjudicator, manual, tfsec |
| MCL51 Vulnerable dependencies | – | osv-scanner, govulncheck, trivy, grype, syft, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, external-scanner, npm-audit |
| MCL52 Package resolution integrity | – | syft, lockfile-check, lockfile-lint, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL53 Mutable build inputs | – | semgrep, checkov, trivy-config, hadolint, zizmor, poutine, scorecard, cosign, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, dockle, pinact |
| MCL54 Cloud IAM scope | – | semgrep, checkov, trivy-config, terraform, prowler, cloud-inventory, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, tfsec, terrascan, parliament |
| MCL55 Network access policy | – | semgrep, checkov, trivy-config, terraform, tflint, prowler, cloud-inventory, ai-a, ai-b, additional-ai, adjudicator, manual, tfsec, terrascan |
| MCL56 Instance metadata protection | – | semgrep, checkov, trivy-config, terraform, prowler, cloud-inventory, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, tfsec, terrascan |
| MCL57 Configuration drift | – | semgrep, checkov, terraform, tflint, prowler, cloud-inventory, ratchet, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness |
| MCL58 Privileged pipeline triggers | – | semgrep, checkov, actionlint, zizmor, poutine, scorecard, ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL59 Workflow expression injection | – | codeql, actionlint, zizmor, ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL60 Independent release gates | – | semgrep, checkov, zizmor, poutine, scorecard, ratchet, meta-check, ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL61 Release provenance | – | semgrep, zizmor, poutine, scorecard, ratchet, meta-check, cosign, ai-a, ai-b, additional-ai, adjudicator, manual, pinact |
| MCL62 CI credential trust | – | semgrep, codeql, checkov, actionlint, zizmor, poutine, scorecard, ai-a, ai-b, additional-ai, adjudicator, manual |
| MCL63 Container isolation | – | semgrep, checkov, trivy-config, hadolint, ai-a, ai-b, additional-ai, adjudicator, manual, proof-harness, terrascan, dockle |
| MCL64 Host file handling | – | semgrep, bandit, gosec, shellcheck, ai-a, ai-b, additional-ai, adjudicator, manual |
