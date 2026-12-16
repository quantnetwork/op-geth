# Attack-surface matrix · op-geth · commit 9413ba84dc3c · regenerated from matrix.json (round 2)

!C/!H/!M/!L/!I open finding (severity letter) · ? gap · M model read · T tool · - not applicable. Coverage per cell (tool / model / both / none), the evidence and the reader are in matrix.json.

Tier | Class | Consensus and headers | Upstream base and consumer pins
---|---|---|---
on-chain | MCL28 Signed message binding | - | -
on-chain | MCL29 Raw signing keys | - | -
on-chain | MCL30 Key separation | - | -
on-chain | MCL31 Signing authority | - | -
on-chain | MCL46 Precision and rounding | - | -
on-chain | MCL49 Transaction policy enforcement | - | -
backend | MCL01 Object ownership (IDOR/BOLA) | - | -
backend | MCL02 Function permissions | - | -
backend | MCL03 Field permissions | - | -
backend | MCL04 Surface inventory drift | - | -
backend | MCL05 Upstream response trust | - | -
backend | MCL07 Fail-open error handling | - | -
backend | MCL08 Token validation (JWT) | - | -
backend | MCL09 API credential lifecycle | - | -
backend | MCL10 Delegated service authority | - | -
backend | MCL11 Role scope | - | -
backend | MCL12 Session state and lifetime | - | -
backend | MCL13 Alternate authentication paths | - | -
backend | MCL14 Credential guessing controls | - | -
backend | MCL15 Query operator injection | - | -
backend | MCL17 Regular expression complexity | - | -
backend | MCL18 Command and argument injection | - | -
backend | MCL19 Template and expression injection | - | -
backend | MCL20 Ambiguous input parsing | - | -
backend | MCL22 Server-side request forgery (SSRF) | - | -
backend | MCL23 Egress guard consistency | - | -
backend | MCL24 Callback authenticity | - | -
backend | MCL25 Outbound credential scope | - | -
backend | MCL26 Transport trust | - | -
backend | MCL32 Rotation and recovery | - | -
backend | MCL37 Sensitive telemetry | - | -
backend | MCL38 Public information exposure | - | -
backend | MCL40 Personal data boundaries | - | -
backend | MCL41 Value and intent binding | - | -
backend | MCL42 Replay and idempotency | - | -
backend | MCL43 Concurrent state changes (TOCTOU) | - | -
backend | MCL44 Compliance enforcement | - | -
backend | MCL45 Workflow state integrity | - | -
backend | MCL65 Audit record integrity | - | -
backend | MCL66 Rate limits | - | -
frontend | MCL16 Prototype pollution | - | -
frontend | MCL21 Stored content injection | - | -
node/protocol | MCL27 Cryptographic context and randomness | - | -
node/protocol | MCL47 Contract and RPC identity | M | -
node/protocol | MCL48 Finality and reorganisations | !L (OG-R2-03, OG-R2-04) | -
node/protocol | MCL50 Transaction submission | - | -
node/protocol | MCL67 Resource bounds | - | -
node/protocol | MCL68 Worker recovery | - | -
node/protocol | MCL69 Economic resource limits | - | -
infra/CI | MCL06 HTTP boundary settings | - | -
infra/CI | MCL33 Secrets in durable artefacts | - | -
infra/CI | MCL34 Runtime secret exposure | - | -
infra/CI | MCL35 Configuration authority | - | -
infra/CI | MCL36 Unsafe feature defaults | - | -
infra/CI | MCL39 Storage lifecycle | - | -
infra/CI | MCL51 Vulnerable dependencies | - | !M (OG-R2-01)
infra/CI | MCL52 Package resolution integrity | - | -
infra/CI | MCL53 Mutable build inputs | - | !M (OG-R2-01, OG-R2-02)
infra/CI | MCL54 Cloud IAM scope | - | -
infra/CI | MCL55 Network access policy | - | -
infra/CI | MCL56 Instance metadata protection | - | -
infra/CI | MCL57 Configuration drift | !L (OG-R2-03) | -
infra/CI | MCL58 Privileged pipeline triggers | - | -
infra/CI | MCL59 Workflow expression injection | - | -
infra/CI | MCL60 Independent release gates | - | -
infra/CI | MCL61 Release provenance | - | -
infra/CI | MCL62 CI credential trust | - | -
infra/CI | MCL63 Container isolation | - | -
infra/CI | MCL64 Host file handling | - | -

Coverage: cells resolved 138 / total 138; remaining '?' 0; tool-covered 0; model-covered 1; both 0; open-finding cells 4
