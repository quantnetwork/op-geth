# Findings · op-geth · regenerated from findings.json (open High and Critical findings removed)

> High-severity findings for this repo are held in a restricted location; ask the security lead (Luke Riley) for access.

Severity | Open | Other | Total
---|---:|---:|---:
Critical | held restricted | - | -
High | held restricted | - | -
Medium | 1 | 0 | 1
Low | 2 | 0 | 2
Info | 1 | 0 | 1

ID | Severity | Status | Class | Location | Tool and proof | Evidence | Fix
---|---|---|---|---|---|---|---
OG-R2-01 | medium | open | MCL51 Vulnerable dependencies | fusion-optimism/go.mod:329 | fable-r2-review s2 | Fusion and TCH pin a fork based on the June 2025 go-ethereum v1.15.11 line. The designated revision was 1,036 commits behind upstream and lacked subsequent security fixes. Rebase onto the current upstream release, reapply the five fork commits and schedule a monthly rebase with a check for upstream lag. | 
OG-R2-03 | low | open | MCL57 Configuration drift | params/config.go:None | fable-r2-review s2 | The genesis hash and fork schedule omit the allowEqualTimestamps flag in OptimismConfig. A new node can start with a different value from its peers and disagree on block validity. Include the flag in the node status handshake or in the rollup configuration hash check in op-node. | 
OG-R2-04 | low | open | MCL48 Finality and reorganisations | consensus/beacon/consensus.go:None | fable-r2-review s2 | With allowEqualTimestamps enabled, consecutive blocks can share the same block.timestamp. Contracts that assume time advances on every block can observe zero elapsed time. Document this behaviour for Fusion contract authors so they can handle that case. | 
OG-R2-02 | info | open | MCL53 Mutable build inputs | fusion-optimism/go.mod:329 | fable-r2-review s2 | Round 1 pinned the optimism branch at a160d1eac9d1 and reported an empty diff. Fusion and TCH build different revisions, as recorded in fusion-optimism/go.mod:329 and tch-fusion-optimism/go.mod:334. Pin each baseline to the commit in the consumer’s go.mod. | 
