# op-geth (Quant fork): security review (round 2, principal bar)

**Repo** quantnetwork/op-geth · **Date** 15 Dec 2026
**Reviewer** Fable. The whole Quant diff is 11 files and was read line by line by the reviewer (excluding generated encoders and tests, which were listed). No Codex run was needed.
**Limits** Static and offline. Upstream go-ethereum and op-geth code is out of scope and is not vouched for here. This internal AI review does not replace an external audit.

## Stage 1 correction: the round-1 baseline reviewed the wrong commit

Round 1 pinned the repository's default branch (`optimism`) at `a160d1eac9d1`, found it identical to upstream, and recorded an empty scope with 69 not-applicable cells (baseline PR #3). That branch is not what Fusion builds.

| Consumer | `go.mod` replace | Commit |
|---|---|---|
| fusion-optimism (`go.mod:329`) | `quantnetwork/op-geth v0.0.0-20261007101452-e214f92ca591` | `e214f92ca59134b782d1460596a072ba60b88eab` |
| tch-fusion-optimism (`go.mod:334`) | `quantnetwork/op-geth v1.101511.1-dev.1.0.20261130145338-9413ba84dc3c` | `9413ba84dc3c5c1a0d3a63ad54e5732fab4a4df3` |

**Designated commit for this review: `9413ba84dc3c`** (it contains `e214f92ca591` as an ancestor). Its merge base with `ethereum-optimism/op-geth` is `6005dd53e1b5` (9 June 2025). GitHub compare: 5 commits ahead of that base, and the fork point is **1,036 commits behind** upstream's `optimism` branch.

## Headline

| # | Finding | Severity | Proof |
|---|---|---|---|
| OG-R2-01 | The execution client that Fusion and TCH build is based on upstream of June 2025 (go-ethereum v1.15.11 line). About 1,000 upstream commits, including every security fix since, are absent | **Medium** (High if the P2P or RPC ports of any op-geth node are reachable from untrusted networks) | s2: compare API |
| OG-R2-02 | Round-1 baseline scope was empty because it pinned a branch nothing builds from | Process | s2 |
| OG-R2-03 | `allowEqualTimestamps` is a consensus rule held in chain config, outside the genesis hash and the fork schedule. Two nodes with different values disagree on block validity with no handshake to detect it | Low | s2, full diff read |
| OG-R2-04 | Contracts on a chain with the flag on can see two or more consecutive blocks with the same `block.timestamp` | Low (informational for contract authors) | s2 |

No Critical or High in the Quant diff itself.

## 1. Purpose and architecture

op-geth is the L2 execution client, driven by op-node over the Engine API, and it is also linked into op-node, op-program and the other Go services as the `go-ethereum` library. Quant's diff does two things:
- **`allowEqualTimestamps`** (`params/config.go`, +38): `ChainConfig.ValidChildTimestamp(parent, child)` returns `child >= parent` when `Optimism.AllowEqualTimestamps` is set and `child > parent` otherwise. Used in `consensus/beacon/consensus.go` (header verification), `eth/catalyst/api.go` (Engine API payload check) and `miner/worker.go` (block building). Purpose: sub-second L2 blocks, where k blocks share one whole-second timestamp and op-node enforces the schedule.
- **Header fields** (`core/types/block.go`, +15, plus regenerated RLP and JSON encoders): `BlockAccessListHash` (EIP-7928) and `SlotNumber` (EIP-7843) as optional trailing fields, so headers of L1s that adopt them hash correctly.

## 2. Assets and trust boundaries

Asset: L2 block validity, and through the library, the correctness of every L1 header hash that op-node and op-program compute. Trusted caller: op-node over the authenticated Engine API (JWT secret).

## 3. Entry points

Changed code is reached from: P2P and sync header verification, Engine API `newPayload` / `forkchoiceUpdated` with attributes, local block building, node start (`core/genesis.go` config load), and any header RLP or JSON decode.

## 4. AuthN and AuthZ

Unchanged from upstream. The diff adds no RPC method, flag or endpoint.

## 5. Data handling

The two header fields are `rlp:"optional"` pointers placed after the existing optional fields, copied in `CopyHeader`, and included by the generated encoders. Optional-tail RLP has a known rule: a later optional field can only be present if all earlier ones are. The generated encoder follows it. Risk to check at runtime: a header from an L1 that sets these fields while an earlier optional field is absent would not round-trip; no such L1 is known.

## 6. Secrets, keys and crypto

None touched.

## 7. State, concurrency and correctness

- Strict monotonicity of `block.timestamp` is relaxed to non-decreasing when the flag is on. All three enforcement points use the same helper, so builder, validator and Engine API agree (read by the reviewer).
- `miner/worker.go`: the forced-time error path now uses the same helper against `genParams.timestamp`. Equivalent to the old condition when the flag is off.
- The diff also fixes an upstream log line that printed the block's time as the parent's.
- `core/genesis.go` refuses any change of the flag once the head is past genesis (`CheckAllowEqualTimestampsCompatible`), with a clear reason in the comment: `CheckCompatible` cannot see the flag. Tests cover it (`core/genesis_equal_timestamp_test.go`, `params/config_op_equal_timestamp_test.go`, `eth/catalyst/api_equal_timestamp_test.go`; not run here because the shallow fetch of this commit failed to unpack and the diff was read through the compare API).
- Effects of equal timestamps to keep in mind: timestamp-activated forks apply to all blocks of the same second together (fine); EIP-4788 style ring buffers keyed by timestamp would overwrite within a second (on OP chains the beacon-root value is the L1 origin's, so repeated values are expected); contracts that assume `block.timestamp` strictly increases per block (rate limits, TWAP accumulators dividing by elapsed time) must handle zero elapsed time.

## 8. Failure modes

A node started with a different flag value on an existing chain stops with `ErrAllowEqualTimestampsChanged`: fail-closed. A fresh node at genesis with the wrong value starts and then rejects or accepts blocks its peers do not (OG-R2-03): the operator sees a sync failure, not a silent fork, if the chain uses equal timestamps; the reverse case (flag on, chain never uses it) is silent and harmless until a malicious peer offers an equal-timestamp header, which the Engine API path would still need op-node to select.

## 9. Dependencies

This is the dependency. OG-R2-01: go-ethereum has shipped security releases since v1.15.11 (the base here), and upstream op-geth has moved about 1,000 commits. Which of those fixes are reachable depends on exposure: P2P (devp2p, snap, discovery) and public RPC are the classic surfaces. The Fusion op-geth nodes sit behind the sequencer gateway and rollup-proxy for user RPC; P2P exposure is a deployment fact not visible here. Recommended: rebase onto the current upstream release and re-apply the 5 commits (they are small and isolated), then keep a monthly rebase.

## 10. Deployment and infra

Not in this repo. The pseudo-version pins in the two consumers are exact commits, which is good practice.

## 11. Observability

The corrected "Invalid timestamp" log now prints both values. No metric counts equal-timestamp blocks.

## 12. Risk register

| ID | Sev | Evidence | Fix |
|---|---|---|---|
| OG-R2-01 | Medium | Compare `ethereum-optimism:optimism...quantnetwork:9413ba84`: ahead 5, behind 1,036, merge base `6005dd53e1b5` | Rebase; add a scheduled "commits behind upstream" check |
| OG-R2-02 | Process | Round-1 README ("HEAD and the upstream merge base were both a160d1ea") vs `go.mod` pins | Baselines must pin the commit named in the consumer's `go.mod` |
| OG-R2-03 | Low | `params/config.go` (flag in `OptimismConfig`), `core/genesis.go` (+8) | Put the flag's value into the node's status handshake or the rollup config hash check in op-node |
| OG-R2-04 | Low | `consensus/beacon/consensus.go` (1 line) | Document for contract authors on Fusion |

**Good.** A minimal, well-commented diff; one helper used at all three enforcement points; an explicit guard against changing a consensus flag mid-chain, with the reasoning written down; tests added for each layer.

## 13. Hypotheses tested

| H | Verdict | Tier |
|---|---|---|
| The reviewed commit is the one consumers build | FAIL for round 1; corrected here | s2 |
| All timestamp checks use one rule | PASS | s2 (3 call sites read) |
| The flag cannot change on a live chain | PASS | s2 (guard read; tests exist, not run) |
| New header fields are optional and copied | PASS | s2 |
| The fork is current with upstream security fixes | FAIL | s2 |

## 14. Confidence and gaps

High confidence on the diff (small and fully read). Not judged: which upstream fixes since June 2025 matter for Fusion's exposure; whether op-program in each consumer mirrors the equal-timestamp rule (tch-fusion-optimism's `go.mod` comment says it was backported; not verified here). Tests were not executed.

## 15. Attack trees

Cheapest path to harm through this repo is not the diff, it is the stale base: find a published go-ethereum or op-geth vulnerability fixed after June 2025 that is reachable on an exposed op-geth port. A second, narrower path: an operator brings up a new node with the wrong flag value (OG-R2-03) and it follows a different chain view from its peers.

## 16. Business-logic abuse

A sequencer could pack many blocks into one second where contracts meter by timestamp. That is the intended feature; contract authors need to know.

## 17. Protocol and crypto

Consensus-rule change outside the fork schedule. Every component that validates L2 headers must carry it: op-geth (done), op-program and Cannon prestate (consumer repos), any third-party verifier.

## 18. Assume breach

Unchanged from upstream: a compromised op-geth node controls L2 execution results it reports to its op-node.

## 19. Supply chain

Two consumers pin two different commits of this fork. The TCH pin is a merge of an external contributor's branch (PR #2). Branch protection and review on this fork were not visible offline.

## 20. Solidity

Not applicable.

## Campaign record

Stage 1: re-designated to `9413ba84dc3c` (see top). Stage 2: with a non-empty diff, the applicable classes are MCL47 (contract and RPC identity: not touched), MCL48 (finality and reorganisations: timestamp rule), MCL51 and MCL53 (vulnerable and mutable dependencies: stale base), MCL57 (configuration drift: flag outside genesis hash); the rest stay not applicable. Stage 3 tools: none re-run. Reason: the object store for this commit could not be fetched into the local clone, and the diff is 11 files read in full. govulncheck against the pinned module in a consumer repo is the right tool for OG-R2-01 and is on the not-run list (not installed). Stage 4: reviewer read. Stage 5: OG-R2-01 feeds any chain that starts with "reach an op-geth port".
