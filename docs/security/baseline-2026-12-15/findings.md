# Findings · op-geth · commit 9413ba84dc3c · regenerated from findings.json (round 2, 15 Dec 2026)

> Severity in findings.json is normalised to critical/high/medium/low/info. Where the review used a conditional or combined wording (for example "High if deployed", "Known"), that wording is kept in the `severity_review` field and in the review itself.

Severity | open | Total
---|---|---
Critical | 0 | 0
High | 0 | 0
Medium | 1 | 1
Low | 2 | 2
Info | 0 | 0
Process | 1 | 1
Total | 4 | 4

All four findings have s2 proof from the static review. OG-R2-01 and OG-R2-02 cite the first consumer pin in the review. The designated commit comes from `tch-fusion-optimism/go.mod:334`. The review gives no source line numbers for the two Go files.

ID | Severity | Status | Class | Location | Tool and proof | Evidence | Fix
---|---|---|---|---|---|---|---
OG-R2-01 | Medium | open | MCL51 Vulnerable dependencies | `fusion-optimism/go.mod:329` | fable-r2-review s2 | Fusion and TCH pin a fork based on the June 2025 go-ethereum v1.15.11 line. The designated revision was 1,036 commits behind upstream and lacked subsequent security fixes. | Rebase onto the current upstream release, reapply the five fork commits and schedule a monthly rebase with a check for upstream lag.
OG-R2-03 | Low | open | MCL57 Configuration drift | `params/config.go` | fable-r2-review s2 | The genesis hash and fork schedule omit the allowEqualTimestamps flag in OptimismConfig. A new node can start with a different value from its peers and disagree on block validity. | Include the flag in the node status handshake or in the rollup configuration hash check in op-node.
OG-R2-04 | Low | open | MCL48 Finality and reorganisations | `consensus/beacon/consensus.go` | fable-r2-review s2 | With allowEqualTimestamps enabled, consecutive blocks can share the same block.timestamp. Contracts that assume time advances on every block can observe zero elapsed time. | Document this behaviour for Fusion contract authors so they can handle that case.
OG-R2-02 | Process | open | MCL53 Mutable build inputs | `fusion-optimism/go.mod:329` | fable-r2-review s2 | Round 1 pinned the optimism branch at a160d1eac9d1 and reported an empty diff. Fusion and TCH build different revisions, as recorded in fusion-optimism/go.mod:329 and tch-fusion-optimism/go.mod:334. | Pin each baseline to the commit in the consumer’s go.mod.

## Tools (stage 3)

Tool | Version | Command (short) | Result counts | Triage
---|---|---|---|---
None run | — | — | No scanner results | 0 false positives dismissed and 0 hits mapped. No output was available for triage.

The reviewer read the 11-file diff through the comparison API, excluding generated encoders and tests from the line-by-line read. All four findings come from that review. The tools directory contains no run log or scanner output.

### Not run

- **Stage 3 scanners** — The pinned commit failed to unpack in the local clone. The reviewer inspected the small diff directly.
- **govulncheck** — The tool was unavailable. The review recommends checking the pinned module in a consumer repository for OG-R2-01.
- **Timestamp tests** — The failed checkout also prevented execution of the genesis, configuration and Engine API tests listed in §7.
