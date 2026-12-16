# Chain review

Section 15 describes two paths with one finding each. CH-01 and CH-02 follow their order in the review. The headings use the headline severities because the review gives no separate chain scores.

## CH-01 · OG-R2-01 · Medium (High if an op-geth P2P or RPC port is reachable from untrusted networks)

**Member** — OG-R2-01. Fusion and TCH use a fork based on upstream code from June 2025.

**Preconditions** — The deployed build must lack a relevant upstream security fix. The affected code must also be reachable through an exposed P2P or RPC port. The review established the age of the fork but left deployment exposure and the applicability of specific fixes unverified (§§9, 14–15).

**What breaks the chain** — Rebase onto a release containing the relevant fix and reapply the five Quant commits. Keeping the affected ports inaccessible to untrusted networks removes the exposure condition. Schedule regular checks for upstream lag.

## CH-02 · OG-R2-03 · Low

**Member** — OG-R2-03. The genesis hash and fork schedule omit the timestamp rule.

**Preconditions** — A fresh node must start at genesis with a different `allowEqualTimestamps` value from its peers. The difference affects validity when the node encounters consecutive blocks with equal timestamps. It can then disagree with peers and fail to sync (§§7–8, 15).

**What breaks the chain** — Check the flag in the node status handshake or in op-node’s rollup configuration hash check. The existing guard in `core/genesis.go` prevents later changes once the head has passed genesis. It cannot detect a mismatch at initial startup.
