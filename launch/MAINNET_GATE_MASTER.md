# Dytallix mainnet master gate list

Canonical data: [LAUNCH_GATES.json](LAUNCH_GATES.json). This document is generated from that file by `node/tools/mainnet-preparation/gate_master.py --write`: edit the JSON, then regenerate this view. Separate packages are evidence archives.

Paths shown as text rather than links, under `decision-register/`, `batch-*/`, `evidence/` and `snapshots/`, name launch evidence records held outside this repository.

Launch: **NO GO**. Formal acceptance: **0/35**. Production records accepted: **0/8**. Final simulations completed: **0/7**.

Current counts: 0 OPEN, 35 PARTIAL, 0 READY FOR ACCEPTANCE, 0 PASS. Partial progress can consist of preparation, implementation or local tests. It is not a percentage of completed acceptance criteria.

**Solo launch profile** (P01, 3 October 2026, [approval](approvals/P01_E05_SOLO_LAUNCH_2026-10-03.json), [trust model](TRUST_MODEL.md)). The founder launches alone. Where a gate asks for independent, named, operator, reviewer or custodian acceptance, these terms apply. Gate requirements are otherwise unchanged, and each concentration of control is disclosed in TRUST_MODEL.md.

- **Independent review or acceptance:** No independent review or audit (P01, 13 November 2026, approvals/P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13.json). The code goes through multiple layers of agentic assessment, labeled as AI; the frozen candidate then has a 30-day freeze and bug review (a public review on GitHub issues with a bug bounty paid in DGT), every finding fixed or answered on the record; and the founder signs off against a written checklist. No audit or independent review is claimed.
- **Independent reproduction:** A clean GitHub Actions runner and a fresh container on the founder's machine each reproduce the release and the genesis files byte for byte.
- **Operator acceptance and genesis hash verification:** The founder, the only operator, records acceptance and verifies the genesis hash on every host.
- **Custodians and signers:** Five people, the founder and four others, hold the five key kits, one each; kit N holds key N of each role (genesis, upgrade, freeze, resume), any three act, and no holder sees another's kit secret (P01, 7 October 2026).
- **Independent monitoring:** A free hosted uptime checker, separate from the hosts, checking every 3 minutes and alerting by e-mail; a free heartbeat service alerts the founder's phone when a host goes quiet (P01, 12 October 2026).
- **On-call coverage:** The founder, paged 24/7, best effort, against the published goals in operations/OBJECTIVES.json.
- **Staging and simulations:** The production hosts before genesis, with rehearsal chain IDs and throwaway keys, then wiped and re-provisioned.

The gate IDs retain their original repository meanings. The conversation crosswalk (`decision-register/gate-consolidation-20260912/CONVERSATION_CROSSWALK.json`) maps the proposed work list without renumbering gates.

Use the reconciliation report (`decision-register/gate-consolidation-20260912/RECONCILIATION_REPORT.md`) for source drift, superseded claims and validation limits. The evidence index (`decision-register/gate-consolidation-20260912/PRIMARY_EVIDENCE_INDEX.json`) preserves all indexed supporting records. Do not add overlapping test counts.

| Gate | Requirement category | Status |
|---|---|---|
| [G01](#g01) | Consensus stability | PARTIAL |
| [G02](#g02) | Consensus safety | PARTIAL |
| [G03](#g03) | PQC correctness | PARTIAL |
| [G04](#g04) | Genesis reproducibility | PARTIAL |
| [G05](#g05) | Genesis allocation correctness | PARTIAL |
| [G06](#g06) | Binary reproducibility | PARTIAL |
| [G07](#g07) | Validator deployment | PARTIAL |
| [G08](#g08) | Validator recovery | PARTIAL |
| [G09](#g09) | State recovery | PARTIAL |
| [G10](#g10) | PQC transaction lifecycle | PARTIAL |
| [G11](#g11) | Wallet reliability | PARTIAL |
| [G12](#g12) | DRT transfers | PARTIAL |
| [G13](#g13) | DGT transfers | PARTIAL |
| [G14](#g14) | DRT supply accounting | PARTIAL |
| [G15](#g15) | DGT supply accounting | PARTIAL |
| [G16](#g16) | Staking | PARTIAL |
| [G17](#g17) | Delegation | PARTIAL |
| [G18](#g18) | Undelegation | PARTIAL |
| [G19](#g19) | Rewards | PARTIAL |
| [G20](#g20) | Fees | PARTIAL |
| [G21](#g21) | Slashing | PARTIAL |
| [G22](#g22) | Governance | PARTIAL |
| [G23](#g23) | Treasury controls | PARTIAL |
| [G24](#g24) | Upgrade procedure | PARTIAL |
| [G25](#g25) | RPC stability | PARTIAL |
| [G26](#g26) | Load capacity | PARTIAL |
| [G27](#g27) | Monitoring | PARTIAL |
| [G28](#g28) | Alerting | PARTIAL |
| [G29](#g29) | Backup procedures | PARTIAL |
| [G30](#g30) | Disaster recovery | PARTIAL |
| [G31](#g31) | Security | PARTIAL |
| [G32](#g32) | Documentation | PARTIAL |
| [G33](#g33) | Developer onboarding | PARTIAL |
| [G34](#g34) | Validator onboarding | PARTIAL |
| [G35](#g35) | No quantum-vulnerable asymmetric cryptography inside the production trust boundary | PARTIAL |

## Status and acceptance rules

- **OPEN:** No credited implementation or preparation evidence for the requirement.
- **PARTIAL:** Credited implementation, tests or preparation exist; required implementation, qualification or acceptance is incomplete.
- **READY FOR ACCEPTANCE:** All implementation and candidate qualification evidence is complete; only authorized formal acceptance remains.
- **PASS:** Every formal acceptance requirement is satisfied with current candidate-bound evidence and the founder's recorded acceptance under acceptance_profile. No independent reviewer accepts any gate (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13).

All 35 gates and eight production records must be accepted for the final compatible candidate set. Complete seven valid simulations under MAINNET_EXECUTION_PLAN.md and obtain explicit launch authorization. No gate status alone authorizes deployment.

<a id="g01"></a>
## G01 — Consensus stability

**Status: PARTIAL**

**Requirement:** Freeze the production consensus profile and limits. Demonstrate stable block production, validator participation and recovery under the approved fault and load conditions.

**Completed work**

- Batch 7 connected CometBFT, ABCI and atomic Rust application commits. Four validators passed quorum-loss and restart checks.
- Batch 8 checked six-node membership and H+2 power transitions.
- The earlier TCP RPC engine candidate passed 154 assertions and six transport checks across four local validators.
- The new private Unix RPC engine and Hyper HTTP adapter passed 154 actual consensus/RPC assertions and six transport checks across four engines. Submission, commitment, receipts and restart used the retained application to isolate the interface change.
- The Linux ARM64 application built from 365 unchanged Rust/Cargo inputs. Four actual restricted systemd services passed 36 checks, including commitment, quorum loss/restoration and restart. This uses the retained TCP RPC engine, not the new IPC/Hyper service profile.
- The selected root-enabled stack passed 182 consensus/client checks plus 6 transport checks natively and 37 checks through actual Linux x86_64 validators. Artifact and source identities remain separately recorded for each run.
- Four native replicas committed ordinary transactions, freeze and resume. They agreed on receipts and control state. Blocks continued during freeze.
- Integrated version 2 emergency anchors and atomic upgrade controls in consensus settlement. Local tests cover mandatory transitions, same-block freeze priority, replay and restart.
- Timing, capacity and fault assumptions are approved: about 5 s blocks with timeout_commit 4 s (P01_E05_VALUES_1_2026-09-30), the capacity, mempool and queue bounds (P01_E05_VALUES_4_2026-10-02, P01_E05_CAPACITY_VALUES_2026-10-10, P01_E05_QUEUE_BOUNDS_2026-10-10), and less than one third of voting power faulty, with no fault tolerated while one validator runs (P01_E05_ENGINEERING_CLOSE_2026-10-03).
- On dytallix-staging-2 at commit 2a652c1, not the current candidate, 30 validator restarts passed against the 300 s target (reported 28.0 s) and 30 network heals against the 120 s target (reported 20.6 s) (launch/simulations/results/campaign/2026-11-05.json).

**Evidence**

- `batch-7/APPROVAL.json`
- `batch-7/REPORT.md`
- `batch-7/TEST_RESULTS.json`
- `batch-7/VALIDATION.json`
- `batch-8/implementation/APPROVAL.json`
- `batch-8/implementation/REPORT.md`
- `batch-8/implementation/TEST_RESULTS.json`
- `batch-8/implementation/VALIDATION.json`
- `decision-register/gate-closure-implementation/engine-runtime/EVIDENCE_DIGESTS.json`
- `decision-register/gate-closure-implementation/engine-runtime/REPORT.md`
- `decision-register/gate-closure-implementation/engine-runtime/RESULTS.json`
- `decision-register/gate-closure-implementation/engine-runtime/evidence/ENGINE_RUNTIME.json`
- `decision-register/gate-closure-implementation/pqc/CANDIDATE.json`
- `decision-register/launch-preparation-workstreams/operations/REPORT.md`
- `decision-register/launch-preparation-workstreams/operations/RESULTS.json`
- `decision-register/production-integration/pqc/ipc-runtime/RESULTS.json`
- `decision-register/production-integration/pqc/ipc-runtime/REPORT.md`
- `decision-register/production-integration/evidence/FINAL_SOURCE_CHECK.json`
- `decision-register/production-integration/linux/retry/RESULTS.json`
- `decision-register/production-integration/linux/retry/REPORT.md`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/integration/RESULTS.json`
- `decision-register/production-boundary-qualification/linux-x86/REPORT.md`
- `decision-register/emergency-release-staging/REPORT.md`
- `decision-register/emergency-release-staging/RESULTS.json`
- `decision-register/emergency-release-staging/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-release-staging/native/REPORT.md`
- `decision-register/emergency-release-staging/native/RESULTS.json`
- `decision-register/emergency-release-staging/review/NATIVE_TOOL_REVIEW.md`
- `decision-register/emergency-release-staging/review/VALIDATION.json`
- `decision-register/emergency-upgrade-execution/REPORT.md`
- `decision-register/emergency-upgrade-execution/RESULTS.json`
- `decision-register/emergency-upgrade-execution/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-upgrade-execution/consensus/RESULTS.json`
- `decision-register/emergency-upgrade-execution/integration/RESULTS.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Fix the exact engine commit and executable hashes (D06-Q01) and the state-sync trust source and snapshot peers (D06-Q02) (launch/DECISIONS_REQUIRED.md).
- Run T05 on the production hosts: at least 180 basic Sends a block for 30 minutes with nothing lost (P01_T06_T05_CAPACITY_RUN_2026-11-10); last rescheduled to 23 November (P01_T06_R03_T05_RESCHEDULE_2026-11-19), and no result is recorded.
- Measure the campaign's performance KPIs and the 15-day endurance run at production values (launch/DECISIONS_REQUIRED.md, simulation plan; launch/simulations/dashboard.json).
- Pass the seven runs on the final candidate and record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Freeze the production consensus profile and limits. Demonstrate stable block production, validator participation and recovery under the approved fault and load conditions.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L08: Controlled staging measurements; approved limits and recovery objectives; no conversion of component rates into TPS.
- L09: Seven complete reviewed frozen-candidate simulation records under the existing execution plan.

**Acceptance authority:** Consensus lead and founder protocol review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Consensus timing, capacity and fault assumptions are approved; restart and network heal passed 30 times each on staging-2. The engine commit (D06-Q01), state-sync trust source and snapshot peers (D06-Q02), T05, performance and endurance remain open.

**Decision and record dependencies:** D06-Q01, D06-Q02, D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 273–341](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 343–417](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1349–1378](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source is pinned in decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json. New Rust implementation has local executable evidence. Prior Linux/native artifacts precede these changes. Production and G35 acceptance remain open.

<a id="g02"></a>
## G02 — Consensus safety

**Status: PARTIAL**

**Requirement:** Demonstrate that the production consensus system preserves finalized history and consistent state under its approved Byzantine fault assumptions, partitions, validator changes and recovery.

**Completed work**

- Signed-header checks followed validator sets from trusted local genesis and confirmed application commitments.
- Local quorum loss stopped commitment and issuance; restored nodes agreed on state and supply.
- Latest four-validator compatibility checks preserve commitment and restart behavior.
- The fault model is approved: less than one third of voting power faulty, none tolerated with one validator (P01_E05_ENGINEERING_CLOSE_2026-10-03). Evidence no longer halts the chain; a first duplicate vote is penalized with removal (CONS-002 DONE, node/docs/mainnet/e04-requirement-triage.md).
- State sync v1 is built: a snapshot restores to the same application hash, and a CI join proves a two-node join (STATE-003 and SYNC-002, node/docs/mainnet/e04-requirement-triage.md).
- The staging double sign of 10 November 2026 is closed: the signing guard (#134) refuses every height up to the halt, and its check passed on dytallix-staging-3 on 11 November (launch/operations/incidents/2026-11-10-staging-double-sign.md, launch/operations/runs/2026-11-11-staging-3-t9.md).

**Evidence**

- `batch-10/REPORT.md`
- `batch-10/TEST_RESULTS.json`
- `batch-10/VALIDATION.json`
- `batch-7/APPROVAL.json`
- `batch-7/REPORT.md`
- `batch-7/TEST_RESULTS.json`
- `batch-7/VALIDATION.json`
- `batch-8/implementation/APPROVAL.json`
- `batch-8/implementation/REPORT.md`
- `batch-8/implementation/TEST_RESULTS.json`
- `batch-8/implementation/VALIDATION.json`
- `batch-9/REPORT.md`
- `batch-9/TEST_RESULTS.json`
- `batch-9/VALIDATION.json`
- `decision-register/gate-closure-implementation/engine-runtime/EVIDENCE_DIGESTS.json`
- `decision-register/gate-closure-implementation/engine-runtime/REPORT.md`
- `decision-register/gate-closure-implementation/engine-runtime/RESULTS.json`
- `decision-register/gate-closure-implementation/engine-runtime/evidence/ENGINE_RUNTIME.json`
- `decision-register/gate-closure-implementation/pqc/CANDIDATE.json`
- `decision-register/launch-preparation-workstreams/security/REPORT.md`
- `decision-register/launch-preparation-workstreams/security/RESULTS.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Decide the state layout freeze (launch/proposals/STATE_001_LAYOUT_FREEZE_2026-11-28.md) and the state-sync trust source and snapshot peers (D06-Q02).
- Run the campaign's fault part on the production hosts and reconcile state and signing safety after each (launch/simulations/dashboard.json).
- Measure catch-up through consensus on a long chain (open item of launch/operations/incidents/2026-11-10-staging-double-sign.md).
- Record the founder's acceptance under acceptance_profile after the public review and the AI review; there is no independent consensus review (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13).

**Acceptance requirement:** Demonstrate that the production consensus system preserves finalized history and consistent state under its approved Byzantine fault assumptions, partitions, validator changes and recovery.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L03: Review scope, frozen candidate hashes, findings, remediation checks and signed acceptance.
- L09: Seven complete reviewed frozen-candidate simulation records under the existing execution plan.

**Acceptance authority:** Consensus lead and founder security review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The fault model is approved, evidence handling and state sync are built, and the staging double sign is closed with the signing guard. The state layout freeze (proposed), fault repetitions on the production hosts and acceptance under the acceptance profile remain open.

**Decision and record dependencies:** D06-Q01, D06-Q02, D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 343–417](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1211–1295](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1381–1513](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Use saved package source and executable hashes for credited results. The active implementation tree has later changes; SOURCE_DRIFT.json records the inspected differences. Changed source needs new qualification.

<a id="g03"></a>
## G03 — PQC correctness

**Status: PARTIAL**

**Requirement:** Freeze and qualify the role-specific PQC architecture, key and signature encodings, domain separation, replay protection, key handling and fail-closed behavior. Complete known-answer, cross-implementation and malformed-input checks.

**Completed work**

- Approved profile selects ML-KEM-768 peer establishment, ML-DSA-65 operational signatures and separate SLH-DSA root authorization.
- Profile migration and actual-engine native/browser interoperability have saved results.
- Earlier maintained root checks passed nine normal tests with 133 subcases and three scoped race tests with 35 subcases. Their saved scope predates the development genesis integration.
- Added a verification-only SLH-DSA helper and disabled development genesis consumer. Three root tests and the actual application CLI verified genesis/root receipt/consumed-sequence atomicity and identical restart.
- The new macOS and Linux ARM64 Go engine inventories have zero detected prohibited packages or symbols. Internal review identifies the two provider entries as disabled stubs, declarations and markers; the existing checker still withholds acceptance.
- Development root initialization and restart now hash actual external genesis/release files and reject mismatches before storage opens. Five focused Rust tests and actual root-enabled native/Linux consensus runs passed.
- The selected native application excludes recorded pre-standard PQC and ML-DSA-87 implementation paths. The same valid development-87 signatures are accepted only in the explicit development build and rejected by strict ordinary, general, recovery and sponsor verification. Actual root helper and native consensus/RPC checks passed.
- Implemented and tested typed development upgrade/halt intent admission with atomic pending receipts and root sequence consumption. Production execution is refused. Existing verifier and Linux candidate do not import this component. Selected Linux application and strict SDK artifacts passed the recorded finite algorithm checks.
- Added explicit private scratch selection and unsuccessful-helper exit reporting to the trusted development root consumer. Seven native tests passed, including real-verifier atomic genesis/restart checks. Reviewed the actual root commit/hash/recovery integration boundary; no production action activated.
- Implemented a development SLH-DSA emergency-control verifier with exact helper refusal protocol, distinct infrastructure errors, canonical authorization bytes, bounded inputs and real-helper verification evidence.
- Built the current SLH-DSA Linux helper. Five Linux checks cover actual emergency verification and refusal/infrastructure outcomes. Recorded the approved three-of-five emergency policy with independent human custody inputs still unset. Actual native execution verified three-of-five freeze/resume, threshold refusal, and recorded control signatures on restart.
- Implemented chain/genesis/candidate/epoch/policy-bound emergency controls, bounded signed windows, evidence-bound resume and action-separated SLH-DSA upgrade verification.
- Root keys are SLH-DSA-SHAKE-256s (P01_E05_CUSTODY_2026-09-30), held as five kits by five people, any three acting (P01_E05_ROOT_KEY_HOLDERS_2026-10-07); production activation A1 to A7, including 3-of-5 root genesis signing, is done (node/docs/architecture/production-activation-v1.md).
- The engine fork's classical code is deleted, so PQC-only is the one build, and check_no_classical.py refuses a classical or TLS crate in CI (gaps 19 and 20, node/docs/mainnet/e04-requirement-triage.md).
- Kit replacement is built (node/docs/architecture/root-kit-replacement-v1.md; launch/GENESIS_FRAMEWORK.md section 7), and the node now decodes its control strictly (P01_E05_KIT_CANONICAL_2026-11-04).

**Evidence**

- `decision-register/engine-wallet-qualification/ACCEPTANCE.json`
- `decision-register/engine-wallet-qualification/APPROVAL.json`
- `decision-register/engine-wallet-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/engine-wallet-qualification/REPORT.md`
- `decision-register/engine-wallet-qualification/TEST_RESULTS.json`
- `decision-register/engine-wallet-qualification/VALIDATION.json`
- `decision-register/gate-closure-implementation/pqc/CANDIDATE.json`
- `decision-register/gate-closure-implementation/pqc/REPORT.md`
- `decision-register/gate-closure-implementation/pqc/TEST_RESULTS.json`
- `decision-register/gate-closure-implementation/root/REPORT.md`
- `decision-register/gate-closure-implementation/root/RESULTS.json`
- `decision-register/pqc-profile/ACCEPTANCE.json`
- `decision-register/pqc-profile/APPROVAL.json`
- `decision-register/pqc-profile/REPORT.md`
- `decision-register/pqc-profile/TEST_RESULTS.json`
- `decision-register/pqc-profile/VALIDATION.json`
- `decision-register/pqc-transport-integration/ACCEPTANCE.json`
- `decision-register/pqc-transport-integration/EVIDENCE_DIGESTS.json`
- `decision-register/pqc-transport-integration/REPORT.md`
- `decision-register/pqc-transport-integration/TEST_RESULTS.json`
- `decision-register/pqc-transport-integration/VALIDATION.json`
- `decision-register/production-integration/root/RESULTS.json`
- `decision-register/production-integration/root/REPORT.md`
- `decision-register/production-integration/pqc/QUALIFICATION.json`
- `decision-register/production-integration/pqc/PROVIDER_SOURCE_REVIEW.json`
- `decision-register/production-integration/evidence/CURRENT_RUST_ARTIFACT_SCREEN.json`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/root/RESULTS.json`
- `decision-register/production-boundary-qualification/root/REPORT.md`
- `decision-register/production-boundary-qualification/integration/RESULTS.json`
- `decision-register/production-profile-finalization/REPORT.md`
- `decision-register/production-profile-finalization/RESULTS.json`
- `decision-register/production-profile-finalization/EVIDENCE_DIGESTS.json`
- `decision-register/production-profile-finalization/evidence/SOURCE_CHECK.json`
- `decision-register/production-profile-finalization/crypto/RESULTS.json`
- `decision-register/production-profile-finalization/evidence/ARTIFACT_INSPECTION.json`
- `decision-register/production-profile-finalization/evidence/APPLICATION_CHECKS.json`
- `decision-register/production-profile-finalization/integration/native01/RUNTIME.json`
- `decision-register/production-profile-finalization/records/ROOT_AUTHORITY_CONTRACT.md`
- `decision-register/linux-release-authority-qualification/REPORT.md`
- `decision-register/linux-release-authority-qualification/RESULTS.json`
- `decision-register/linux-release-authority-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/linux-release-authority-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/linux-release-authority-qualification/root/REPORT.md`
- `decision-register/linux-release-authority-qualification/root/RESULTS.json`
- `decision-register/linux-release-authority-qualification/linux/RESULTS.json`
- `decision-register/linux-release-authority-qualification/providers/REPORT.md`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/root-helper/REPORT.md`
- `decision-register/native-staging-production-closure/root-helper/RESULTS.json`
- `decision-register/native-staging-production-closure/review/ROOT_HELPER_REVIEW.json`
- `decision-register/native-staging-production-closure/root/INTEGRATION_CONTRACT.md`
- `decision-register/emergency-transaction-freeze/REPORT.md`
- `decision-register/emergency-transaction-freeze/RESULTS.json`
- `decision-register/emergency-transaction-freeze/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-transaction-freeze/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-transaction-freeze/verifier/REPORT.md`
- `decision-register/emergency-transaction-freeze/verifier/RESULTS.json`
- `decision-register/emergency-transaction-freeze/state/REPORT.md`
- `decision-register/emergency-release-staging/REPORT.md`
- `decision-register/emergency-release-staging/RESULTS.json`
- `decision-register/emergency-release-staging/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-release-staging/linux/REPORT.md`
- `decision-register/emergency-release-staging/linux/evidence/ARTIFACT_HANDOFF.json`
- `decision-register/emergency-release-staging/policy/APPROVAL.json`
- `decision-register/emergency-release-staging/native/REPORT.md`
- `decision-register/emergency-release-staging/native/RESULTS.json`
- `decision-register/emergency-release-staging/review/NATIVE_TOOL_REVIEW.md`
- `decision-register/emergency-release-staging/review/VALIDATION.json`
- `decision-register/emergency-upgrade-execution/REPORT.md`
- `decision-register/emergency-upgrade-execution/RESULTS.json`
- `decision-register/emergency-upgrade-execution/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-upgrade-execution/emergency/RESULTS.json`
- `decision-register/emergency-upgrade-execution/verifier/RESULTS.json`
- `decision-register/emergency-upgrade-execution/review/VALIDATION.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Confirm the four other holders, rehearse the ceremony and fill the custody packets (D10-Q03; launch/GENESIS_FRAMEWORK.md section 6, steps 2 to 4).
- Bind known-answer, cross-implementation and malformed-input checks to the frozen candidate.
- Resolve the G35 provider boundaries and record the founder's acceptance under acceptance_profile; there is no independent cryptographic review (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13).

**Acceptance requirement:** Freeze and qualify the role-specific PQC architecture, key and signature encodings, domain separation, replay protection, key handling and fail-closed behavior. Complete known-answer, cross-implementation and malformed-input checks.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L02: Frozen source, locks, build environment, executables, configuration templates and provider inventories; the founder's G35 acceptance. Final production genesis bytes are bound at L11.
- L03: Review scope, frozen candidate hashes, findings, remediation checks and signed acceptance.
- L10: Explicit ceremony authorization, public key validation, custody roles and recovery procedures. Never export private material.

**Acceptance authority:** Cryptography lead and founder cryptographic review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The PQC profile, SLH-DSA root custody design, 3-of-5 root signing and the PQC-only build are in place. Holder custody packets (D10-Q03), G35, final-candidate known-answer, cross-implementation and malformed-input checks, and acceptance remain open.

**Decision and record dependencies:** D10-Q01, D10-Q02, D10-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 535–613](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1297–1378](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source is pinned in decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json. New Rust implementation has local executable evidence. Prior Linux/native artifacts precede these changes. Production and G35 acceptance remain open.

<a id="g04"></a>
## G04 — Genesis reproducibility

**Status: PARTIAL**

**Requirement:** Generate deterministic production genesis from approved explicit inputs. Hash the final bytes. Require independent reproduction and identical genesis-hash verification by every validator.

**Completed work**

- Deterministic development generator passed 38 tests.
- Seven retained Rust application checks verified initialization, commitment binding and restart.
- Maintained typed input checks passed 53 tests and ten supported fixture checks. They bind exact native/application bytes, amounts, vesting, validator mappings and public peer pins. Source reconciliation preserves unsupported root, governance and approval fields.
- A public-evidence checker bound 17 populated record references to saved file hashes;17 tests passed. The packet accounts for all 34 existing canonical question IDs and preserves 141 unset reference fields.
- The genesis builder writes one mode per build; a production build writes the production mode with all three root controls, and the production rehearsal rebuilds byte for byte (A7, node/docs/architecture/production-activation-v1.md; node/docs/mainnet/e05-genesis-builder.md).
- Network identity is approved: dytallix-mainnet-1, with the genesis time set at the final freeze (P01_E05_CHAIN_IDENTITY_2026-10-03).
- All 225 E05 values are approved, derived or dropped, and none is open (launch/E05_INTAKE.md).

**Evidence**

- `batch-6/APPROVAL.json`
- `batch-6/REPORT.md`
- `batch-6/TEST_RESULTS.json`
- `batch-6/VALIDATION.json`
- `decision-register/launch-preparation-workstreams/genesis/DEPENDENCIES.json`
- `decision-register/launch-preparation-workstreams/genesis/REPORT.md`
- `decision-register/launch-preparation-workstreams/genesis/RESULTS.json`
- `decision-register/launch-preparation-workstreams/genesis/evidence/CONSUMER_CHECK.json`
- `decision-register/parallel-tracks-20260912/track-4/EVIDENCE_MANIFEST.json`
- `decision-register/parallel-tracks-20260912/track-4/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-4/TEST_RESULTS.json`
- `decision-register/production-integration/records/bindings/RESULTS.json`
- `decision-register/production-integration/records/bindings/REPORT.md`
- `decision-register/production-integration/records/bindings/CONSUMER_RECONCILIATION/RESULTS.json`
- `decision-register/production-integration/records/RECORD_CHECK.json`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/records/RESULTS.json`
- `decision-register/production-boundary-qualification/records/DECISION_QUEUE.md`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Complete the launch records: allocation and DRT bootstrap rows, treasury, validator register and pin plan (launch/E05_INTAKE.md, Records).
- Freeze the final inputs, including the allocation ledger and the genesis time (launch/GENESIS_FRAMEWORK.md section 6, step 8).
- Reproduce the digest, have three of five holders sign it, and record the genesis digest (D13-Q02; section 6, step 9).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Generate deterministic production genesis from approved explicit inputs. Hash the final bytes. Require independent reproduction and identical genesis-hash verification by every validator.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L04: Explicit beneficiary schedules, base-unit totals, approved parameters and deterministic input/output comparison.
- L10: Explicit ceremony authorization, public key validation, custody roles and recovery procedures. Never export private material.
- L11: Exact serialized production genesis bytes, public keys, file hashes and approved protocol commitments; verification by CI reproduction and the founder; completed final candidate/key/genesis record bindings for acceptance before L13.

**Acceptance authority:** Release lead, founder genesis verification with CI reproduction and validator operators. The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The production genesis builder, its byte-for-byte rehearsal and every E05 value are built or approved. The launch records (D08-Q01, D08-Q03, D02-Q02, D09-Q02, D12-Q01), the final input freeze and the signed genesis digest (D13-Q02) remain open.

**Decision and record dependencies:** D08-Q01, D08-Q02, D08-Q03, D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D10-Q01, D10-Q02, D10-Q03, D13-Q01, D13-Q02, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 615–679](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Latest selected source and saved snapshots were verified in decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json. Earlier results remain bound to their original saved artifacts. The new builds and runtime checks are local qualification, not a production release freeze.

<a id="g05"></a>
## G05 — Genesis allocation correctness

**Status: PARTIAL**

**Requirement:** Reconcile every production genesis allocation to the approved supply in integer base units. Verify recipients, custody, vesting, delegation, validator funding and initial DRT bootstrap.

**Completed work**

- Approved DGT allocation is one billion tokens, 10^15 base units at six decimals, with shares 30/20/15/15/20.
- Genesis preparation checks bucket totals, unique accounts, explicit vesting and funded stake.
- Eight record packets preserve approved totals without inventing beneficiaries or initial mint authority.
- Added typed cross-file checks for supplied allocation amounts, vesting, funded delegations and operator mappings. The development fixture passed supported checks without changing approved economics or granting recipient/custody acceptance.
- All 1,000,000,000 DGT are issued at genesis and never minted again (D05-Q02, P01_E04_POLICY_2026-09-29).
- The DRT bootstrap stays at 1,000,000 DRT, with only its per-account rows open (P01_E05_DRT_SUPPLY_2026-10-10).
- Each bucket is one publicly listed founder account (P01_E05_SOLO_LAUNCH_2026-10-03), and the five root key holders get 20,000 DGT each from Team and advisors (P01_E05_ROOT_KEY_HOLDERS_2026-10-07).

**Evidence**

- `batch-6/APPROVAL.json`
- `batch-6/REPORT.md`
- `batch-6/TEST_RESULTS.json`
- `batch-6/VALIDATION.json`
- `decision-register/launch-preparation-workstreams/genesis/DEPENDENCIES.json`
- `decision-register/launch-preparation-workstreams/genesis/REPORT.md`
- `decision-register/launch-preparation-workstreams/genesis/RESULTS.json`
- `decision-register/launch-preparation-workstreams/genesis/evidence/CONSUMER_CHECK.json`
- `decision-register/parallel-tracks-20260912/track-4/EVIDENCE_MANIFEST.json`
- `decision-register/parallel-tracks-20260912/track-4/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-4/TEST_RESULTS.json`
- `decision-register/production-integration/records/bindings/RESULTS.json`
- `decision-register/production-integration/records/bindings/REPORT.md`
- `decision-register/production-integration/records/REPORT.md`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Record the holder wallet addresses (D08-Q01) and decide the DRT bootstrap accounts, holders included as proposed (D08-Q03; launch/GENESIS_FRAMEWORK.md section 1).
- Decide the treasury account and custody (D02-Q02) and the validator self-bond amount (D09-Q02).
- Freeze the allocation ledger with bucket, holder, validator and DRT bootstrap rows and reconcile it to the generated genesis (launch/GENESIS_FRAMEWORK.md section 6, step 8).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Reconcile every production genesis allocation to the approved supply in integer base units. Verify recipients, custody, vesting, delegation, validator funding and initial DRT bootstrap.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L01: Verified preparable fields; approved input policy and role assignments. Final candidate, production-key and genesis bindings remain pending until L11-L13.
- L04: Explicit beneficiary schedules, base-unit totals, approved parameters and deterministic input/output comparison.
- L10: Explicit ceremony authorization, public key validation, custody roles and recovery procedures. Never export private material.
- L11: Exact serialized production genesis bytes, public keys, file hashes and approved protocol commitments; verification by CI reproduction and the founder; completed final candidate/key/genesis record bindings for acceptance before L13.

**Acceptance authority:** Economics lead, custodians and founder genesis verification with CI reproduction. The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** DGT issuance at genesis, the bucket accounts, the holder grants and the 1,000,000 DRT bootstrap are approved. Wallet addresses (D08-Q01), bootstrap rows (D08-Q03), treasury (D02-Q02), the validator self-bond (D09-Q02) and the final ledger remain open.

**Decision and record dependencies:** D05-Q01, D05-Q02, D08-Q01, D08-Q02, D08-Q03, D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D13-Q01, D13-Q02. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 419–533](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 615–679](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

<a id="g06"></a>
## G06 — Binary reproducibility

**Status: PARTIAL**

**Requirement:** Freeze the full production source and artifact set, build environment, locks, checksums, container image, dependency inventory and release manifest. Reproduce identical production binaries on an independent clean machine.

**Completed work**

- Release tooling verified 1,121 archived source files, four Go lock files and manifests for two earlier executables. Sixteen tests and seven transition rejection subcases passed.
- Earlier macOS arm64 and Linux arm64 engine rebuilds match locally within their saved candidate scope.
- Two fresh-target wallet WASM builds match each other and all four maintained generated assets.
- New macOS and Linux ARM64 Go IPC engine artifacts each passed a byte-identical same-host rebuild. The standalone native Hyper adapter build passed with 30 locked registry packages and 1,938 source files checked. The updated native Rust application also built successfully.
- Built and retained the exact Linux ARM64 application ELF with the explicit default feature set. Recorded locked dependency resolution, toolchain identity, 365 unchanged source/Cargo hashes, exported artifact hash and linked-provider hashes. This was not an independent or byte-identical application rebuild.
- The selected application and adapter built for Linux x86_64 with pinned Rust 1.88.0 and 385 unchanged source inputs. Native node and SDK registry files were verified against locked archives; exact executables and library closures are retained.
- The selected native build records exact source and compiler identities and reuses pinned freshly compiled/tested LZ4+Snappy archives. Native artifact inspection and compatibility compilation passed. This is not independent or clean production release reproduction.
- Built and inspected Linux x86_64 release application, adapter and strict SDK CLI. The CLI builds from a verified standalone source archive. Retained exact source, dependency, native archive, artifact and library hashes. Source archives repeat identically; the adapter matches the previous local artifact. This is not independent full-release reproduction.
- Preserved the prior sealed Linux release and verified 1917 retained files. Ran the unchanged packaged strict CLI natively on Hetzner. Bound the new helper source to local test evidence; no rebuilt Linux application or independent reproduction is claimed.
- Rebuilt the current Linux x86_64 application and updated root helper from pinned source and dependency inputs. Inspected exact artifacts and preserved prior evidence. The pinned application/helper ran in the native four-node fixture.
- Pinned 429 current source files, preserved the prior sealed artifact evidence and recorded commands and test-source hashes for the changed Rust implementation.
- The E06 release is built: a pinned builder makes static Linux x86_64 binaries with SHA256SUMS, SHA512SUMS, a build record and an SBOM (release/README.md, P01_E06_RELEASE_2026-10-05, P01_E06_STATIC_RELEASE_2026-10-05).
- CI builds the release set twice on separate runners and requires identical checksums, build records and SBOMs (.github/workflows/mainnet-release.yml).
- There is no node container; nodes run natively under the supervisor, and only the builder image is published (release/README.md).

**Evidence**

- `decision-register/gate-closure-implementation/pqc/CANDIDATE.json`
- `decision-register/gate-closure-implementation/pqc/REPORT.md`
- `decision-register/gate-closure-implementation/pqc/TEST_RESULTS.json`
- `decision-register/gate-closure-implementation/wallet/REPORT.md`
- `decision-register/gate-closure-implementation/wallet/RESULTS.json`
- `decision-register/launch-preparation-workstreams/release/EVIDENCE_DIGESTS.json`
- `decision-register/launch-preparation-workstreams/release/REPORT.md`
- `decision-register/launch-preparation-workstreams/release/RESULTS.json`
- `decision-register/parallel-tracks-20260912/track-4/EVIDENCE_MANIFEST.json`
- `decision-register/parallel-tracks-20260912/track-4/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-4/TEST_RESULTS.json`
- `decision-register/pqc-build-boundary/ACCEPTANCE.json`
- `decision-register/pqc-build-boundary/EVIDENCE_DIGESTS.json`
- `decision-register/pqc-build-boundary/REPORT.md`
- `decision-register/pqc-build-boundary/TEST_RESULTS.json`
- `decision-register/pqc-build-boundary/VALIDATION.json`
- `decision-register/production-integration/pqc/QUALIFICATION.json`
- `decision-register/production-integration/pqc/http-adapter/RESULTS.json`
- `decision-register/production-integration/root/RESULTS.json`
- `decision-register/production-integration/evidence/CURRENT_RUST_ARTIFACT_SCREEN.json`
- `decision-register/production-integration/linux/retry/RESULTS.json`
- `decision-register/production-integration/linux/retry/evidence/BUILD_TOOLCHAIN.json`
- `decision-register/production-integration/linux/retry/evidence/LINUX_APPLICATION_INVENTORY.json`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/linux-x86/REPORT.md`
- `decision-register/production-boundary-qualification/rust/RESULTS.json`
- `decision-register/production-boundary-qualification/sdk/RESULTS.json`
- `decision-register/production-profile-finalization/REPORT.md`
- `decision-register/production-profile-finalization/RESULTS.json`
- `decision-register/production-profile-finalization/EVIDENCE_DIGESTS.json`
- `decision-register/production-profile-finalization/evidence/SOURCE_CHECK.json`
- `decision-register/production-profile-finalization/evidence/PINNED_NATIVE_ARCHIVES.json`
- `decision-register/production-profile-finalization/evidence/BUILT_ARTIFACT.json`
- `decision-register/production-profile-finalization/evidence/LOCAL_TOOLS.json`
- `decision-register/production-profile-finalization/evidence/APPLICATION_CHECKS.json`
- `decision-register/linux-release-authority-qualification/REPORT.md`
- `decision-register/linux-release-authority-qualification/RESULTS.json`
- `decision-register/linux-release-authority-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/linux-release-authority-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/linux-release-authority-qualification/linux/REPORT.md`
- `decision-register/linux-release-authority-qualification/linux/RESULTS.json`
- `decision-register/linux-release-authority-qualification/sdk/REPORT.md`
- `decision-register/linux-release-authority-qualification/sdk/LINUX_BUNDLE_REPORT.md`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/staging/REPORT.md`
- `decision-register/native-staging-production-closure/root-helper/REPORT.md`
- `decision-register/emergency-release-staging/REPORT.md`
- `decision-register/emergency-release-staging/RESULTS.json`
- `decision-register/emergency-release-staging/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-release-staging/linux/REPORT.md`
- `decision-register/emergency-release-staging/linux/evidence/ARTIFACT_HANDOFF.json`
- `decision-register/emergency-release-staging/linux/VALIDATION.json`
- `decision-register/emergency-release-staging/native/REPORT.md`
- `decision-register/emergency-release-staging/native/RESULTS.json`
- `decision-register/emergency-release-staging/review/NATIVE_TOOL_REVIEW.md`
- `decision-register/emergency-release-staging/review/VALIDATION.json`
- `decision-register/emergency-upgrade-execution/REPORT.md`
- `decision-register/emergency-upgrade-execution/RESULTS.json`
- `decision-register/emergency-upgrade-execution/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-upgrade-execution/integration/RESULTS.json`
- `decision-register/emergency-upgrade-execution/review/SOURCE_SNAPSHOT.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Freeze and tag the release candidate after the staging runs (P01_E06_REVIEW_ORDER_2026-10-10; review.e06.freeze in launch/simulations/dashboard.json).
- Hold the 30-day public review and the AI review of the frozen candidate, fix, and build the final candidate (launch/GENESIS_FRAMEWORK.md section 6, step 6).
- Bind the release manifest's SHA-512 into the genesis at the final freeze (release/README.md).
- Complete the G35 provider review and record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Freeze the full production source and artifact set, build environment, locks, checksums, container image, dependency inventory and release manifest. Reproduce identical production binaries on an independent clean machine.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L02: Frozen source, locks, build environment, executables, configuration templates and provider inventories; the founder's G35 acceptance. Final production genesis bytes are bound at L11.
- L12: Authenticated approved distribution, signer/revocation checks and per-host exact artifact/config/genesis equality.

**Acceptance authority:** Release lead and founder build review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The reproducible release, its pinned builder and the two-runner CI comparison are built. The frozen and tagged release candidate (E06), the G35 provider review and acceptance under the acceptance profile remain open.

**Decision and record dependencies:** D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 719–755](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1297–1347](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source is pinned in decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json. New Rust implementation has local executable evidence. Prior Linux/native artifacts precede these changes. Production and G35 acceptance remain open.

<a id="g07"></a>
## G07 — Validator deployment

**Status: PARTIAL**

**Requirement:** Deploy the production validator stack repeatedly from clean approved servers using documented automation. Configure security, genesis, keys, peers, monitoring, logs and backups; synchronize and join consensus.

**Completed work**

- Three historical Hetzner candidate assets and preparation records are preserved.
- Maintained supervisor, systemd unit and manifest template now cover the engine, bridge and application.
- Fifteen Linux supervisor tests, systemd syntax verification and three Linux engine/bridge startup-refusal checks passed. Actual macOS supervision passed 19 assertions.
- Completed an actual Linux ARM64 systemd run with four restricted service instances, the Rust application, bridge and retained TCP RPC engine. Thirty-six checks passed, including a signed Send and restart. Mainnet host configuration remained unchanged.
- Four actual x86_64 validators ran the combined root-enabled application/IPC/Hyper stack under UID 10001 and passed 37 checks. This is process-supervisor evidence, separate from the earlier ARM 64 systemd run.
- Ran the selected Linux stack under four actual systemd units in an isolated emulated container. The maintained unit and supervisor were unchanged. Service restrictions, consensus participation and local restart evidence are recorded with fixture and emulator limits.
- Inspected three known Hetzner hosts without changing persistent configuration. Ran two bounded native CLI startup commands under transient isolated services on one shared host. Existing workloads and cleanup were verified; the full validator suite did not run.
- Extended service supervision with explicit pinned emergency verifier configuration and private scratch validation. All 56 service tests passed, including twelve new checks. Selected Falkenstein for bounded temporary native staging under the user website-preservation constraint. Fifty native lifecycle assertions passed inside one transient unit with four supervisors. Scoped cleanup and protected service/listener preservation passed.
- Prepared current emergency and upgrade application changes for the next native qualification. No remote deployment occurred; the prior service-preservation record remains unchanged.
- Candidate 15 development-only native admission passed on four nodes. Both cancellation and both owner-loss cases passed. The two deadline cases did not qualify. The controlled SIGSTOP probe was denied before injection; all case cleanup and protected-host afterchecks passed.
- Three additional native normal-admission trials produced 24 exact post-GO helper exit samples. Each trial passed owned cleanup and Falkenstein/Ashburn preservation checks. The samples do not qualify either deadline case.
- The host layout is approved: two Hetzner hosts, the private validator and the sentry that serves clients, on Ubuntu 24.04 from digest-checked sealed bundles, kept at 4 GB with a 3 GiB node limit (P01_E05_HOSTS_2026-10-06, P01_E05_TWO_SEATS_2026-10-11, P01_T06_STAGING_HOST_MEMORY_2026-11-13).
- dytallix-staging-3 was installed on the staging hosts on 11 November 2026, and host_install.py verify passed in the T9 drill (P01_T06_STAGING_3_INSTALL_2026-11-11, launch/operations/runs/2026-11-11-staging-3-t9.md).
- Monitoring, alert routing and off-host backups are approved (P01_E05_MONITORING_SERVICES_2026-10-12, P01_E05_ALERT_ROUTING_2026-10-14, P01_E05_DISASTER_RECOVERY_2026-10-07), and the validator unit keeps Restart=no (P01_T06_RESTART_POLICY_2026-11-13).

**Evidence**

- `decision-register/gate-closure-implementation/services/REPORT.md`
- `decision-register/gate-closure-implementation/services/RESULTS.json`
- `decision-register/gate-closure-implementation/services/VALIDATION.json`
- `decision-register/launch-preparation-workstreams/operations/REPORT.md`
- `decision-register/launch-preparation-workstreams/operations/RESULTS.json`
- `decision-register/ordinary-client-compatibility/ACCEPTANCE.json`
- `decision-register/ordinary-client-compatibility/APPROVAL.json`
- `decision-register/ordinary-client-compatibility/REPORT.md`
- `decision-register/ordinary-client-compatibility/TEST_RESULTS.json`
- `decision-register/ordinary-client-compatibility/VALIDATION.json`
- `decision-register/parallel-tracks-20260912/track-4/EVIDENCE_MANIFEST.json`
- `decision-register/parallel-tracks-20260912/track-4/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-4/TEST_RESULTS.json`
- `decision-register/production-integration/linux/retry/RESULTS.json`
- `decision-register/production-integration/linux/retry/REPORT.md`
- `decision-register/production-integration/linux/retry/evidence/LINUX_SYSTEMD_QUALIFICATION.json`
- `decision-register/production-integration/records/ROLE_NOMINATIONS.json`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/integration/RESULTS.json`
- `decision-register/production-boundary-qualification/integration/linux02/RUNTIME.json`
- `decision-register/linux-release-authority-qualification/REPORT.md`
- `decision-register/linux-release-authority-qualification/RESULTS.json`
- `decision-register/linux-release-authority-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/linux-release-authority-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/linux-release-authority-qualification/services/REPORT.md`
- `decision-register/linux-release-authority-qualification/services/RESULTS.json`
- `decision-register/linux-release-authority-qualification/services/SELECTED_COMPONENT_INPUTS.json`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/staging/REPORT.md`
- `decision-register/native-staging-production-closure/staging/RESULTS.json`
- `decision-register/native-staging-production-closure/staging/native-smoke/RESULT.json`
- `decision-register/emergency-release-staging/REPORT.md`
- `decision-register/emergency-release-staging/RESULTS.json`
- `decision-register/emergency-release-staging/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-release-staging/service/REPORT.md`
- `decision-register/emergency-release-staging/service/TEST_RESULTS.json`
- `decision-register/emergency-release-staging/staging/REPORT.md`
- `decision-register/emergency-release-staging/native/REPORT.md`
- `decision-register/emergency-release-staging/native/RESULTS.json`
- `decision-register/emergency-release-staging/review/NATIVE_TOOL_REVIEW.md`
- `decision-register/emergency-release-staging/review/VALIDATION.json`
- `decision-register/emergency-upgrade-execution/REPORT.md`
- `decision-register/emergency-upgrade-execution/RESULTS.json`
- `decision-register/emergency-upgrade-execution/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json`
- `decision-register/cross-binary-release/native-launch-owner/execution-policy/production-owner-integration-v1/helper-candidate15-admission-native-v1/ADMISSION_RECORD.json`
- `decision-register/cross-binary-release/native-launch-owner/execution-policy/production-owner-integration-v1/helper-candidate15-supervisor-cancel-native-v1/TRIAL_RECORD.json`
- `decision-register/cross-binary-release/native-launch-owner/execution-policy/production-owner-integration-v1/helper-candidate15-application-cancel-native-v1/TRIAL_RECORD.json`
- `decision-register/cross-binary-release/native-launch-owner/execution-policy/production-owner-integration-v1/helper-candidate15-supervisor-owner-loss-trace-v2-native-v1/TRIAL_RECORD.json`
- `decision-register/cross-binary-release/native-launch-owner/execution-policy/production-owner-integration-v1/helper-candidate15-application-owner-loss-trace-v2-native-v1/TRIAL_RECORD.json`
- `decision-register/cross-binary-release/native-launch-owner/execution-policy/production-owner-integration-v1/helper-candidate15-deadline-timing-diagnostic-v1/DIAGNOSTIC_RECORD.json`
- `decision-register/cross-binary-release/native-launch-owner/execution-policy/production-owner-integration-v1/helper-candidate15-supervisor-deadline-stall-native-v1/FAILURE_RECORD.json`
- `decision-register/cross-binary-release/native-launch-owner/execution-policy/production-owner-integration-v1/helper-candidate15-deadline-method-assessment-2026-09-24/NATIVE_MEASUREMENT_2026-09-24.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Choose the hosting and storage providers (D12-Q03) and release the pin plan (D12-Q01) (launch/GENESIS_FRAMEWORK.md section 7; launch/E05_INTAKE.md).
- Run the E03 negative-peer tests and T05 on the production hosts; both are still planned (launch/simulations/dashboard.json).
- Qualify both deadline cases and run the full service checks on one current candidate (carried over; no newer record found).
- Rebuild the hosts clean for each of the seven runs on the final candidate (launch/MAINNET_EXECUTION_PLAN.md) and record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Deploy the production validator stack repeatedly from clean approved servers using documented automation. Configure security, genesis, keys, peers, monitoring, logs and backups; synchronize and join consensus.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L01: Verified preparable fields; approved input policy and role assignments. Final candidate, production-key and genesis bindings remain pending until L11-L13.
- L05: Host identities, configuration digests, restricted services, backup/restore proof and alert delivery acknowledgement.
- L12: Authenticated approved distribution, signer/revocation checks and per-host exact artifact/config/genesis equality.

**Acceptance authority:** SRE lead and named validator operators. The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The two-host layout, sealed-bundle install, monitoring and backups are approved, and staging-3 installed and verified on the staging hosts. Hosting and storage providers (D12-Q03), the pin plan (D12-Q01), E03, T05 and repeated clean installs remain open.

**Decision and record dependencies:** D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 757–801](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source is pinned in decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json. New Rust implementation has local executable evidence. Prior Linux/native artifacts precede these changes. Production and G35 acceptance remain open.

<a id="g08"></a>
## G08 — Validator recovery

**Status: PARTIAL**

**Requirement:** Recover and replace validators through documented procedures while preserving finalized state, key custody and exclusive signing. Meet approved recovery objectives and rejoin consensus safely.

**Completed work**

- Five four-validator local recovery/replacement drills passed 261 checks.
- All five existing receipts persisted on all validators and new blocks committed after restart.
- Maintained supervision demonstrated actual macOS stop/start/restart behavior.
- The actual four-service Linux ARM64 run preserved all peer identities and the committed receipt on every node after restart. Heights advanced from four to six. The disposable same-host test does not establish off-host replacement or stale-signing safety.
- The combined x86_64 run preserved four peer identities, root-required database state and matching receipts after restart. Equal-height application anchors matched across the four nodes.
- Verified same-fixture graceful restart and manual recovery after one selected engine crash under systemd. The fixture retains signing state and committed receipts. This does not qualify off-host recovery or stale signer restoration.
- Normal frozen and resumed restarts preserved control history, peer identities and the persistent upgrade hold. Signing-state positions and same-position digests were checked.
- Local actual-database checks preserve emergency and upgrade state across failed commit, lost acknowledgement and restart. Public custody intake now validates required evidence structure.
- Validator recovery (T9, recovery.py) is built with the signing guard and the sentry hold (#134), proven by the CI validator-recovery-drill step, and passed on the staging hosts of dytallix-staging-3 on 11 November 2026: 834 s from declaration to the first block after the halt, against the 8-hour objective (launch/operations/runs/2026-11-11-staging-3-t9.md).
- The staging double sign of 10 November 2026 is closed; P01 decided on 13 November 2026 that the validator unit keeps Restart=no and starts only by hand after the guard and the sentry hold (launch/approvals/P01_T06_RESTART_POLICY_2026-11-13.json).

**Evidence**

- `batch-8/implementation/APPROVAL.json`
- `batch-8/implementation/REPORT.md`
- `batch-8/implementation/TEST_RESULTS.json`
- `batch-8/implementation/VALIDATION.json`
- `decision-register/gate-closure-implementation/services/REPORT.md`
- `decision-register/gate-closure-implementation/services/RESULTS.json`
- `decision-register/gate-closure-implementation/services/VALIDATION.json`
- `decision-register/launch-preparation-workstreams/operations/REPORT.md`
- `decision-register/launch-preparation-workstreams/operations/RESULTS.json`
- `decision-register/launch-preparation-workstreams/operations/evidence/ENGINE_OPERATIONS.json`
- `decision-register/production-integration/linux/retry/RESULTS.json`
- `decision-register/production-integration/linux/retry/evidence/LINUX_SYSTEMD_QUALIFICATION.json`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/integration/RESULTS.json`
- `decision-register/production-boundary-qualification/integration/linux02/RUNTIME.json`
- `decision-register/linux-release-authority-qualification/REPORT.md`
- `decision-register/linux-release-authority-qualification/RESULTS.json`
- `decision-register/linux-release-authority-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/linux-release-authority-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/linux-release-authority-qualification/services/REPORT.md`
- `decision-register/linux-release-authority-qualification/services/RESULTS.json`
- `decision-register/emergency-release-staging/REPORT.md`
- `decision-register/emergency-release-staging/RESULTS.json`
- `decision-register/emergency-release-staging/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-release-staging/native/REPORT.md`
- `decision-register/emergency-release-staging/native/RESULTS.json`
- `decision-register/emergency-release-staging/review/NATIVE_TOOL_REVIEW.md`
- `decision-register/emergency-release-staging/review/VALIDATION.json`
- `decision-register/emergency-upgrade-execution/REPORT.md`
- `decision-register/emergency-upgrade-execution/RESULTS.json`
- `decision-register/emergency-upgrade-execution/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-upgrade-execution/integration/RESULTS.json`
- `decision-register/emergency-upgrade-execution/custody/RESULTS.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Measure catch-up through consensus for a long chain against the 6-hour objective (incident 2026-11-10, still open).
- Run the validator recovery drill on the production hosts with rehearsal identities, 3 to 5 times for the campaign (campaign.faults.validator_host).
- Decide the validator-isolated alert (launch/proposals/T06_SENTRY_WATCH_2026-11-28.md).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Recover and replace validators through documented procedures while preserving finalized state, key custody and exclusive signing. Meet approved recovery objectives and rejoin consensus safely.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L06: Signer exclusivity, backup epoch, anti-double-sign state, state compatibility and reviewed source/target upgrade pair.

**Acceptance authority:** Validator operators, SRE lead and founder recovery review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Validator recovery with the signing guard is built and passed once on staging hosts with a short chain. Catch-up time through consensus on a long chain, the drill on the production hosts, the alert when the validator loses its sentry (proposed) and acceptance under the acceptance profile remain open.

**Decision and record dependencies:** D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D10-Q01, D10-Q02, D10-Q03, D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 343–417](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 953–1025](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source is pinned in decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json. New Rust implementation has local executable evidence. Prior Linux/native artifacts precede these changes. Production and G35 acceptance remain open.

<a id="g09"></a>
## G09 — State recovery

**Status: PARTIAL**

**Requirement:** Restore application and consensus state after the required failures. Verify finalized history, balances, supply, stake, receipts and signing safety after every recovery.

**Completed work**

- Atomic application commits and retry/reopen checks cover balances, fees, nonces, receipts and authority.
- Stopped backup restored 79 files and exact committed state; five receipts persisted across four validators.
- Latest supervision checks confirm restart commitment, without adding database-restore coverage.
- Added durable emergency state and immutable receipts to the existing atomic commit batch. Development recovery validates control history; application restart also repeats cryptographic verification.
- State sync v1 is built: snapshots at the E05 interval, chunk checks, restore to the same application hash, and a restored node that passes its startup check and follows the chain (node/docs/architecture/state-sync-v1.md; tests a_snapshot_restores_on_an_empty_node_and_the_chain_continues and restore_refuses_untrusted_or_altered_snapshots; the CI state sync join).
- Off-host disaster recovery is built: the sentry's daily encrypted snapshot to a second provider and the restore drill (restore_drill.py, CI restore drill; node/docs/architecture/disaster-recovery-v1.md).
- Startup reads only the blocks after the startup checkpoint; the complete check runs on a stopped copy (P01_T06_STARTUP_CHECK_SCOPE_2026-11-13).

**Evidence**

- `decision-register/gate-closure-implementation/services/REPORT.md`
- `decision-register/gate-closure-implementation/services/RESULTS.json`
- `decision-register/gate-closure-implementation/services/VALIDATION.json`
- `decision-register/launch-preparation-workstreams/operations/REPORT.md`
- `decision-register/launch-preparation-workstreams/operations/RESULTS.json`
- `decision-register/launch-preparation-workstreams/operations/evidence/ENGINE_OPERATIONS.json`
- `decision-register/ordinary-runtime-integration/ACCEPTANCE.json`
- `decision-register/ordinary-runtime-integration/APPROVAL.json`
- `decision-register/ordinary-runtime-integration/REPORT.md`
- `decision-register/ordinary-runtime-integration/TEST_RESULTS.json`
- `decision-register/ordinary-runtime-integration/VALIDATION.json`
- `decision-register/emergency-transaction-freeze/REPORT.md`
- `decision-register/emergency-transaction-freeze/RESULTS.json`
- `decision-register/emergency-transaction-freeze/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-transaction-freeze/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-transaction-freeze/integration/REPORT.md`
- `decision-register/emergency-transaction-freeze/integration/RESULTS.json`
- `decision-register/emergency-transaction-freeze/state/REPORT.md`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Run the restore drill on the production hosts, 3 to 5 times (campaign.faults.sentry_rebuild), and the quarterly complete check on a stopped copy.
- Verify finalized history, state hashes, supply, stake and signer exclusivity in each run (T6 reconciliation).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Restore application and consensus state after the required failures. Verify finalized history, balances, supply, stake, receipts and signing safety after every recovery.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L06: Signer exclusivity, backup epoch, anti-double-sign state, state compatibility and reviewed source/target upgrade pair.

**Acceptance authority:** Storage/SRE leads and founder recovery review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Snapshot restore, off-host backup and restore, and bounded restart are built and tested in CI. The restore drill on the production hosts, its measured times against the 4-hour sentry objective and acceptance under the acceptance profile remain open.

**Decision and record dependencies:** D06-Q01, D06-Q02, D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 953–1025](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source and saved evidence are checked in decision-register/emergency-transaction-freeze/evidence/SOURCE_CHECK.json. Emergency freeze and resume qualification is limited to the recorded development profile and test environment. Production activation and G35 acceptance remain blocked.

<a id="g10"></a>
## G10 — PQC transaction lifecycle

**Status: PARTIAL**

**Requirement:** Qualify the complete PQC transaction lifecycle from account authority and exact signing bytes through admission, commitment, fees, receipts and persistence. Reject wrong keys, networks, replay and stale authorization.

**Completed work**

- All twelve ordinary actions share current-key, generation, debit-owner, fee and atomic storage checks. The local runtime acceptance map links 20 requirements to 69 named tests.
- Recovery signing, sponsored fees and all-path protections have retained local evidence.
- Native and browser modules passed actual-engine transaction, fee, nonce, replay and restart checks; latest engine run adds 154 assertions and six transport checks.
- The native client passed submission, commitment, receipt and restart checks through four actual engines and four Hyper adapters. The 160-check result uses the retained application; the new root consumer has separate application-CLI evidence. These results are not a combined root-enabled network qualification.
- A native CLI submitted a signed Send through the actual Linux engine RPC. It stayed uncommitted without quorum, committed after quorum returned and produced matching receipts on four nodes before and after service restart. This run uses the retained TCP RPC engine.
- The selected local ordinary CLI reused unchanged command logic, rejected HTTPS/external endpoints and proxies, and passed command/SDK checks plus native and Linux consensus receipt/restart paths.
- Exercised the extracted strict Linux CLI through the actual adapter, IPC bridge, consensus engine and application. Verified submission, no-quorum behavior, commitment, matching receipts and restart persistence in the isolated service fixture.
- Integrated development emergency controls with ordinary transaction admission and execution. Freeze controls take priority throughout their block; frozen user actions cannot consume fees or nonces. Resume permits user actions only from the next block.
- The actual Linux client submitted through the native consensus RPC path. A fresh current-nonce transaction was refused specifically during freeze, then committed after resume with one nonce increment and matching replica receipts.
- The SDK and CLI verify state proofs to the state root and the application hash, and the CLI pins the chain before signing (node/docs/mainnet/e04-requirement-triage.md, gap 8, K-c1 and K-d).
- The transaction attack family is built: all 17 types, including wrong-key signatures, the wrong chain, expired transactions, stale and conflicting nonces and re-signed copies, each counted only when the node refuses it for the type's reason (attacks.py; node/docs/mainnet/launch-rehearsals.md).

**Evidence**

- `decision-register/engine-wallet-qualification/ACCEPTANCE.json`
- `decision-register/engine-wallet-qualification/APPROVAL.json`
- `decision-register/engine-wallet-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/engine-wallet-qualification/REPORT.md`
- `decision-register/engine-wallet-qualification/TEST_RESULTS.json`
- `decision-register/engine-wallet-qualification/VALIDATION.json`
- `decision-register/gate-closure-implementation/engine-runtime/EVIDENCE_DIGESTS.json`
- `decision-register/gate-closure-implementation/engine-runtime/REPORT.md`
- `decision-register/gate-closure-implementation/engine-runtime/RESULTS.json`
- `decision-register/gate-closure-implementation/engine-runtime/evidence/ENGINE_RUNTIME.json`
- `decision-register/gate-closure-implementation/pqc/CANDIDATE.json`
- `decision-register/gate-closure-implementation/wallet/REPORT.md`
- `decision-register/gate-closure-implementation/wallet/RESULTS.json`
- `decision-register/ordinary-runtime-integration/ACCEPTANCE.json`
- `decision-register/ordinary-runtime-integration/APPROVAL.json`
- `decision-register/ordinary-runtime-integration/REPORT.md`
- `decision-register/ordinary-runtime-integration/TEST_RESULTS.json`
- `decision-register/ordinary-runtime-integration/VALIDATION.json`
- `decision-register/ordinary-signing-implementation/APPROVAL.json`
- `decision-register/ordinary-signing-implementation/REPORT.md`
- `decision-register/ordinary-signing-implementation/TEST_RESULTS.json`
- `decision-register/ordinary-signing-implementation/VALIDATION.json`
- `decision-register/pqc-build-boundary/ACCEPTANCE.json`
- `decision-register/pqc-build-boundary/EVIDENCE_DIGESTS.json`
- `decision-register/pqc-build-boundary/REPORT.md`
- `decision-register/pqc-build-boundary/TEST_RESULTS.json`
- `decision-register/pqc-build-boundary/VALIDATION.json`
- `decision-register/recovery-acceptance-followup/ACCEPTANCE_STATUS.json`
- `decision-register/recovery-acceptance-followup/REPORT.md`
- `decision-register/recovery-acceptance-followup/TEST_RESULTS.json`
- `decision-register/recovery-acceptance-followup/VALIDATION.json`
- `decision-register/recovery-fee-implementation/ACCEPTANCE_STATUS.json`
- `decision-register/recovery-fee-implementation/APPROVAL.json`
- `decision-register/recovery-fee-implementation/REPORT.md`
- `decision-register/recovery-fee-implementation/TEST_RESULTS.json`
- `decision-register/recovery-fee-implementation/VALIDATION.json`
- `decision-register/recovery-signing/APPROVAL.json`
- `decision-register/recovery-signing/REPORT.md`
- `decision-register/recovery-signing/TEST_RESULTS.json`
- `decision-register/recovery-signing/VALIDATION.json`
- `decision-register/production-integration/pqc/ipc-runtime/RESULTS.json`
- `decision-register/production-integration/pqc/ipc-runtime/REPORT.md`
- `decision-register/production-integration/root/RESULTS.json`
- `decision-register/production-integration/linux/retry/evidence/LINUX_SYSTEMD_QUALIFICATION.json`
- `decision-register/production-integration/linux/retry/evidence/COMMITTED_RECEIPT.json`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/sdk/RESULTS.json`
- `decision-register/production-boundary-qualification/integration/RESULTS.json`
- `decision-register/linux-release-authority-qualification/REPORT.md`
- `decision-register/linux-release-authority-qualification/RESULTS.json`
- `decision-register/linux-release-authority-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/linux-release-authority-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/linux-release-authority-qualification/services/REPORT.md`
- `decision-register/linux-release-authority-qualification/services/RESULTS.json`
- `decision-register/linux-release-authority-qualification/sdk/LINUX_BUNDLE_REPORT.md`
- `decision-register/emergency-transaction-freeze/REPORT.md`
- `decision-register/emergency-transaction-freeze/RESULTS.json`
- `decision-register/emergency-transaction-freeze/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-transaction-freeze/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-transaction-freeze/integration/REPORT.md`
- `decision-register/emergency-transaction-freeze/integration/RESULTS.json`
- `decision-register/emergency-release-staging/REPORT.md`
- `decision-register/emergency-release-staging/RESULTS.json`
- `decision-register/emergency-release-staging/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-release-staging/native/REPORT.md`
- `decision-register/emergency-release-staging/native/RESULTS.json`
- `decision-register/emergency-release-staging/review/NATIVE_TOOL_REVIEW.md`
- `decision-register/emergency-release-staging/review/VALIDATION.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Verify block headers in the SDK, deferred as later (API-003, decision 3), so state proofs rest on a verified application hash; no receipt inclusion proof is recorded (node/docs/mainnet/e04-requirement-triage.md; node/docs/architecture/clients-v1.md).
- Run the transaction family on the staging hosts, at least 3,000 attempts per type with zero successes (P01_T06_SIMULATION_INPUTS_2026-10-14).
- Run R01 on the final candidate on the production hosts (node/docs/mainnet/launch-rehearsals.md; launch/GENESIS_FRAMEWORK.md section 6, step 7).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Qualify the complete PQC transaction lifecycle from account authority and exact signing bytes through admission, commitment, fees, receipts and persistence. Reject wrong keys, networks, replay and stale authorization.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** Runtime and wallet leads; founder transaction review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Clients verify state proofs and the transaction attack family is built and runs in CI. Header verification, receipt inclusion, the attack runs on the staging hosts, R01 on the final candidate and acceptance under acceptance_profile remain open.

**Decision and record dependencies:** D04-Q01, D04-Q02, D10-Q01, D10-Q02, D10-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 535–613](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 803–857](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1033–1093](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source and saved evidence are checked in decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json. Package reports identify exact build, platform, test and staging scope. Approved policy does not grant production activation or G35 acceptance.

<a id="g11"></a>
## G11 — Wallet reliability

**Status: PARTIAL**

**Requirement:** Qualify wallet creation, encrypted key storage, persistence, import/recovery, signing, fees, nonces, failures, RPC reconnect, device/application restart and upgrades. Prevent silent loss of asset access.

**Completed work**

- Actual browser signing, commitment, nonce/fee changes and four-RPC receipt agreement were observed in the earlier exact-engine run.
- Track 3 passed 48 module tests and 29 browser harness cases, including session loss after reload.
- Latest batch integrated the regressions into maintained source and reproduced all four generated wallet assets.
- The underlying ordinary SDK and explicit local HTTP CLI passed focused signing/client checks and combined consensus receipt/restart tests. No new hosted-browser qualification is claimed.
- The strict Linux SDK bundle now has native help/version startup evidence on Hetzner in addition to the prior local bundle and service tests. This queue did not run the hosted wallet or qualify durable wallet custody.
- Keystore v2 encrypts each private key with AES-256-GCM under an Argon2id key and refuses version 1 files for signing until `dytallix wallet migrate` (#298; node/docs/architecture/keystore-v2.md).
- P01 made the CLI the launch wallet, with key creation, encrypted keystore, recovery, signing, fees and receipts; a graphical wallet is post-mainnet work (P01_E05_ENGINEERING_CLOSE_2026-10-03).
- The SDK and CLI reach remote nodes over the post-quantum client channel with pinned endpoint keys, and check_no_classical.py refuses any TLS crate in the mainnet lockfiles in CI (#302 to #306; node/docs/mainnet/e04-requirement-triage.md, gap 19).

**Evidence**

- `decision-register/engine-wallet-qualification/ACCEPTANCE.json`
- `decision-register/engine-wallet-qualification/APPROVAL.json`
- `decision-register/engine-wallet-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/engine-wallet-qualification/REPORT.md`
- `decision-register/engine-wallet-qualification/TEST_RESULTS.json`
- `decision-register/engine-wallet-qualification/VALIDATION.json`
- `decision-register/gate-closure-implementation/wallet/REPORT.md`
- `decision-register/gate-closure-implementation/wallet/RESULTS.json`
- `decision-register/parallel-tracks-20260912/track-3/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-3/TEST_RESULTS.json`
- `decision-register/pqc-build-boundary/ACCEPTANCE.json`
- `decision-register/pqc-build-boundary/EVIDENCE_DIGESTS.json`
- `decision-register/pqc-build-boundary/REPORT.md`
- `decision-register/pqc-build-boundary/TEST_RESULTS.json`
- `decision-register/pqc-build-boundary/VALIDATION.json`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/sdk/RESULTS.json`
- `decision-register/production-boundary-qualification/integration/RESULTS.json`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/staging/REPORT.md`
- `decision-register/native-staging-production-closure/decisions/REPORT.md`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Verify block headers in the SDK, deferred as later (API-003, decision 3), so state proofs rest on a verified application hash; no receipt inclusion proof is recorded (node/docs/mainnet/e04-requirement-triage.md; node/docs/architecture/clients-v1.md).
- Run the wallet fleet on the staging hosts: create, fund, sign at tracked nonces and submit through the client channel (load.py; node/docs/mainnet/launch-rehearsals.md, T3).
- Run R01 and R06 on the final candidate on the production hosts (node/docs/mainnet/launch-rehearsals.md).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Qualify wallet creation, encrypted key storage, persistence, import/recovery, signing, fees, nonces, failures, RPC reconnect, device/application restart and upgrades. Prevent silent loss of asset access.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** Wallet lead, custody reviewer and founder client review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The CLI is the launch wallet, with the encrypted keystore and the client channel built. Header verification, the wallet fleet on the staging hosts, R01 and R06 on the final candidate and acceptance under acceptance_profile remain open.

**Decision and record dependencies:** D04-Q01, D04-Q02, D10-Q01, D10-Q02, D10-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 803–857](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source and saved evidence are checked in decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json. The root-helper change has native local tests; the prior Linux application predates it. Native Hetzner qualification in this queue covers strict CLI startup only. No full native validator staging or production acceptance is claimed.

<a id="g12"></a>
## G12 — DRT transfers

**Status: PARTIAL**

**Requirement:** Execute signed DRT transfers through the frozen network. Verify authorization, balances, fees, failures, replay protection and restart persistence; reconcile all balance changes to global DRT supply.

**Completed work**

- Shared six-decimal units and ordinary signed Send execution have local checks.
- Actual-engine native/browser runs check successful transfers, charged failures, out-of-gas, nonce changes, receipts and restart.
- The DRT bootstrap is 1,000,000 DRT, DRT has no supply cap, and every transaction fee is burned at the end of its block (P01_E05_DRT_SUPPLY_2026-10-10).
- A basic transfer costs 1 DRT, governed between 0.1 and 10 DRT; the first transfer to an address burns a 10 DRT creation fee (P01_E05_VALUES_2_2026-09-30, D04-Q01; launch/MAINNET_V1_SPEC.md, Accounts).
- The load generator signs DRT and DGT sends with the release CLI, and the reconciliation report checks genesis plus emitted minus burned; both are proven in CI (load.py, reconcile.py; node/docs/mainnet/launch-rehearsals.md, T3 and T6).

**Evidence**

- `decision-register/engine-wallet-qualification/ACCEPTANCE.json`
- `decision-register/engine-wallet-qualification/APPROVAL.json`
- `decision-register/engine-wallet-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/engine-wallet-qualification/REPORT.md`
- `decision-register/engine-wallet-qualification/TEST_RESULTS.json`
- `decision-register/engine-wallet-qualification/VALIDATION.json`
- `decision-register/gate-closure-implementation/engine-runtime/EVIDENCE_DIGESTS.json`
- `decision-register/gate-closure-implementation/engine-runtime/REPORT.md`
- `decision-register/gate-closure-implementation/engine-runtime/RESULTS.json`
- `decision-register/gate-closure-implementation/engine-runtime/evidence/ENGINE_RUNTIME.json`
- `decision-register/gate-closure-implementation/pqc/CANDIDATE.json`
- `decision-register/ordinary-runtime-integration/ACCEPTANCE.json`
- `decision-register/ordinary-runtime-integration/APPROVAL.json`
- `decision-register/ordinary-runtime-integration/REPORT.md`
- `decision-register/ordinary-runtime-integration/TEST_RESULTS.json`
- `decision-register/ordinary-runtime-integration/VALIDATION.json`
- `decision-register/parallel-tracks-20260912/track-4/EVIDENCE_MANIFEST.json`
- `decision-register/parallel-tracks-20260912/track-4/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-4/TEST_RESULTS.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Decide the DRT bootstrap rows, including whether the root key holders' accounts receive a share (D08-Q03, OPEN in launch/MAINNET_DECISION_REGISTER.json; launch/GENESIS_FRAMEWORK.md section 7).
- Run the transaction family on the staging hosts, at least 3,000 attempts per type (P01_T06_SIMULATION_INPUTS_2026-10-14).
- Run R01 and R06 on the final candidate with supply reconciled at each checkpoint (node/docs/mainnet/launch-rehearsals.md).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Execute signed DRT transfers through the frozen network. Verify authorization, balances, fees, failures, replay protection and restart persistence; reconcile all balance changes to global DRT supply.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** Runtime/economics leads and founder accounting review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The bootstrap amount, transfer fee and fee burn are approved, and the load and reconciliation tools are built. The bootstrap rows (D08-Q03), transfers on the staging hosts, R01 and R06 and acceptance under acceptance_profile remain open.

**Decision and record dependencies:** D04-Q01, D04-Q02, D05-Q01, D05-Q02, D08-Q01, D08-Q02, D08-Q03, D10-Q01, D10-Q02, D10-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 419–533](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1033–1093](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

<a id="g13"></a>
## G13 — DGT transfers

**Status: PARTIAL**

**Requirement:** Execute signed DGT transfers through the frozen network. Enforce ownership and vesting restrictions. Verify balances, fees, failures, replay protection and persistence against global DGT supply.

**Completed work**

- Shared DGT units and cap checks are implemented.
- Ordinary execution checks actual debit owners and rejects locked stake-only funds for unrestricted transfers.
- All 1,000,000,000 DGT are issued at genesis and the runtime mint path is removed (P01_E04_POLICY_2026-09-29, D05-Q02).
- Genesis holds one founder account per bucket, and the five root key holders receive 20,000 DGT each, unlocked (P01_E05_SOLO_LAUNCH_2026-10-03; P01_E05_ROOT_KEY_HOLDERS_2026-10-07; launch/GENESIS_FRAMEWORK.md section 1).
- The load generator signs DGT sends with the release CLI, proven in CI (load.py; node/docs/mainnet/launch-rehearsals.md, T3).

**Evidence**

- `batch-6/APPROVAL.json`
- `batch-6/REPORT.md`
- `batch-6/TEST_RESULTS.json`
- `batch-6/VALIDATION.json`
- `decision-register/launch-preparation-workstreams/genesis/REPORT.md`
- `decision-register/launch-preparation-workstreams/genesis/RESULTS.json`
- `decision-register/ordinary-runtime-integration/ACCEPTANCE.json`
- `decision-register/ordinary-runtime-integration/APPROVAL.json`
- `decision-register/ordinary-runtime-integration/REPORT.md`
- `decision-register/ordinary-runtime-integration/TEST_RESULTS.json`
- `decision-register/ordinary-runtime-integration/VALIDATION.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Decide the D08-Q01 rows: addresses, amounts and whether any vesting applies; production vesting is neither approved nor built (launch/GENESIS_FRAMEWORK.md sections 1 and 7).
- Run the transaction family, including spending more than the eligible balance, on the staging hosts, at least 3,000 attempts per type (P01_T06_SIMULATION_INPUTS_2026-10-14).
- Run R01 and R06 on the final candidate on the production hosts (node/docs/mainnet/launch-rehearsals.md).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Execute signed DGT transfers through the frozen network. Enforce ownership and vesting restrictions. Verify balances, fees, failures, replay protection and persistence against global DGT supply.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** Runtime/economics leads and founder accounting review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** DGT is all issued at genesis with no mint, and the load tools send DGT in CI. The recipient rows and any vesting (D08-Q01), DGT transfers on the staging hosts, R01 and R06 and acceptance under acceptance_profile remain open.

**Decision and record dependencies:** D05-Q01, D05-Q02, D08-Q01, D08-Q02, D08-Q03, D10-Q01, D10-Q02, D10-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 419–533](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1033–1093](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

<a id="g14"></a>
## G14 — DRT supply accounting

**Status: PARTIAL**

**Requirement:** Define DRT supply authority and parameters. Prove that minted minus burned amounts equal supply changes, rewards reconcile to issuance, and fees reconcile to custody/distribution/burning under all supported outcomes.

**Completed work**

- Approved epoch scheduling splits each budget 40/30/30 with a separate remainder reserve. Only issued block amounts enter supply.
- Atomic writes bind controller state, observations, issuance, pools, fees, claims and receipts. Retry and restart tests prevent duplicate issuance.
- Actual-engine tests retain local supply agreement through quorum loss and restart.
- The issuance controller is approved: 1,000 DRT a block, falling linearly to 500 above 50% utilization, over 17,280-block epochs, with the observation derived from committed blocks (P01_E05_VALUES_2_2026-09-30; P01_E05_VALUES_3_2026-09-30; P01_E04_POLICY_2026-09-29, D01-Q02).
- DRT has no cap: supply is the 1,000,000 DRT bootstrap plus emitted minus burned, and every fee is burned in its block (P01_E05_DRT_SUPPLY_2026-10-10).
- The per-block supply check reads running account totals (#269; node/docs/mainnet/e04-requirement-triage.md, gap 5), and the reconciliation report is proven in CI (reconcile.py; node/docs/mainnet/launch-rehearsals.md, T6).

**Evidence**

- `batch-6/issuance-timing/APPROVAL.json`
- `batch-6/issuance-timing/REPORT.md`
- `batch-6/issuance-timing/TEST_RESULTS.json`
- `batch-6/issuance-timing/VALIDATION.json`
- `batch-7/APPROVAL.json`
- `batch-7/REPORT.md`
- `batch-7/TEST_RESULTS.json`
- `batch-7/VALIDATION.json`
- `decision-register/ordinary-runtime-integration/ACCEPTANCE.json`
- `decision-register/ordinary-runtime-integration/APPROVAL.json`
- `decision-register/ordinary-runtime-integration/REPORT.md`
- `decision-register/ordinary-runtime-integration/TEST_RESULTS.json`
- `decision-register/ordinary-runtime-integration/VALIDATION.json`
- `decision-register/parallel-tracks-20260912/track-4/EVIDENCE_MANIFEST.json`
- `decision-register/parallel-tracks-20260912/track-4/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-4/TEST_RESULTS.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Decide the DRT bootstrap rows (D08-Q03, OPEN in launch/MAINNET_DECISION_REGISTER.json).
- Rescale the proportional gain if the capacity tests (T05) show blocks cannot fill completely (P01_E05_VALUES_3_2026-09-30). T05 is scheduled for 23 November 2026 (P01_T06_R03_T05_RESCHEDULE_2026-11-19); no T05 result is in the repository.
- Reconcile supply at every checkpoint of R01 to R06 on the final candidate (node/docs/mainnet/launch-rehearsals.md, Integrity).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Define DRT supply authority and parameters. Prove that minted minus burned amounts equal supply changes, rewards reconcile to issuance, and fees reconcile to custody/distribution/burning under all supported outcomes.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L04: Explicit beneficiary schedules, base-unit totals, approved parameters and deterministic input/output comparison.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** Economics/runtime leads and founder supply review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The controller, observation, bootstrap amount and fee burn are approved; running totals and the reconciliation report are built. The bootstrap rows (D08-Q03), reconciliation in R01 to R06 and acceptance under acceptance_profile remain open.

**Decision and record dependencies:** D01-Q01, D01-Q02, D02-Q01, D02-Q02, D03-Q01, D04-Q01, D04-Q02, D05-Q01, D05-Q02, D08-Q01, D08-Q02, D08-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 419–533](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1033–1093](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

<a id="g15"></a>
## G15 — DGT supply accounting

**Status: PARTIAL**

**Requirement:** Enforce the approved DGT cap and exact integer supply reconciliation across genesis, transfers, vesting, staking, unbonding, penalties and withdrawals. Define initial mint and any future mint/burn authority.

**Completed work**

- One billion DGT and six decimals are approved; integer allocation totals reconcile to 10^15 base units.
- Lifecycle and penalty custody tests preserve funded principal and separate penalty reserve.
- Genesis preparation checks allocation totals, funded stake and vesting input consistency.
- The DGT total is fixed: all of it is issued at genesis, nothing mints it later and none is burned (P01_E04_POLICY_2026-09-29, D05-Q02).
- Penalized DGT moves to a permanent escrow nothing can spend, and penalties v1 is built, PN-a to PN-d (P01_E04_PENALTIES_2026-09-30; commit 09c8ce0; node/docs/architecture/penalties-v1.md).
- Running account totals hold liquid uDGT and uDRT, and the per-block check reads no other account (#269; node/docs/mainnet/e04-requirement-triage.md, gap 5).

**Evidence**

- `batch-6/APPROVAL.json`
- `batch-6/REPORT.md`
- `batch-6/TEST_RESULTS.json`
- `batch-6/VALIDATION.json`
- `batch-8/implementation/APPROVAL.json`
- `batch-8/implementation/REPORT.md`
- `batch-8/implementation/TEST_RESULTS.json`
- `batch-8/implementation/VALIDATION.json`
- `batch-9/REPORT.md`
- `batch-9/TEST_RESULTS.json`
- `batch-9/VALIDATION.json`
- `decision-register/launch-preparation-workstreams/genesis/REPORT.md`
- `decision-register/launch-preparation-workstreams/genesis/RESULTS.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Decide the D08-Q01 rows: addresses, amounts and any vesting (OPEN in launch/MAINNET_DECISION_REGISTER.json).
- Decide where the founder keeps the bucket and treasury keys (launch/GENESIS_FRAMEWORK.md section 7, open).
- Reconcile supply at every checkpoint of R01 to R06 on the final candidate, with DGT unchanged (node/docs/mainnet/launch-rehearsals.md, Integrity).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Enforce the approved DGT cap and exact integer supply reconciliation across genesis, transfers, vesting, staking, unbonding, penalties and withdrawals. Define initial mint and any future mint/burn authority.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L04: Explicit beneficiary schedules, base-unit totals, approved parameters and deterministic input/output comparison.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** Economics/runtime leads and founder supply review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The fixed total, no mint, the penalty escrow and running totals are approved and built. The D08-Q01 rows and any vesting, reconciliation in R01 to R06 and acceptance under acceptance_profile remain open.

**Decision and record dependencies:** D05-Q01, D05-Q02, D08-Q01, D08-Q02, D08-Q03, D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 419–533](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1033–1093](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

<a id="g16"></a>
## G16 — Staking

**Status: PARTIAL**

**Requirement:** Qualify funded staking, exact bonded voting power, self-bond eligibility, validator participation and reward entitlement. Preserve principal and vesting restrictions across H+2 changes, failures and restart.

**Completed work**

- Batch 8 implements one power unit per effective bonded uDGT, funded self-bond checks and H+2 activation.
- Local six-node lifecycle checks cover registration, delegation, unbonding, key rotation and exit.
- Ordinary runtime integrates signed stake actions with fees and atomic persistence.
- Validator values are approved: at most 16 active, governed between 4 and 32, and a 100,000 DGT minimum self-bond, governed between 10,000 and 1,000,000 DGT (P01_E05_VALUES_2_2026-09-30, D09-Q01).
- At launch the founder runs the only validator, with its self-bond from the Ecosystem growth bucket (P01_E05_SOLO_LAUNCH_2026-10-03).
- The staking attack family is built: seven types signed by the release CLI and the validator key tool, proven by the CI staking-campaign step (staking.py, #113; node/docs/mainnet/launch-rehearsals.md).

**Evidence**

- `batch-6/integration-followup/APPROVAL.json`
- `batch-6/integration-followup/REPORT.md`
- `batch-6/integration-followup/TEST_RESULTS.json`
- `batch-6/integration-followup/VALIDATION.json`
- `batch-8/implementation/APPROVAL.json`
- `batch-8/implementation/REPORT.md`
- `batch-8/implementation/TEST_RESULTS.json`
- `batch-8/implementation/VALIDATION.json`
- `decision-register/ordinary-runtime-integration/ACCEPTANCE.json`
- `decision-register/ordinary-runtime-integration/APPROVAL.json`
- `decision-register/ordinary-runtime-integration/REPORT.md`
- `decision-register/ordinary-runtime-integration/TEST_RESULTS.json`
- `decision-register/ordinary-runtime-integration/VALIDATION.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Decide the initial validator register and self-bond amount (D09-Q02, OPEN in launch/MAINNET_DECISION_REGISTER.json; launch/GENESIS_FRAMEWORK.md section 7).
- Run the staking family on the staging hosts, at least 3,000 attempts per type (P01_T06_SIMULATION_INPUTS_2026-10-14).
- Run R01 and R06 on the final candidate, with bonding, unbonding to maturity and claims (node/docs/mainnet/launch-rehearsals.md).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Qualify funded staking, exact bonded voting power, self-bond eligibility, validator participation and reward entitlement. Preserve principal and vesting restrictions across H+2 changes, failures and restart.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** Validator/economics leads and founder lifecycle review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Validator limits are approved, the solo launch is decided and the staking attack family is built. The initial register and self-bond amount (D09-Q02), staking on the staging hosts, R01 and R06 and acceptance under acceptance_profile remain open.

**Decision and record dependencies:** D02-Q01, D02-Q02, D08-Q01, D08-Q02, D08-Q03, D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 343–417](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1033–1093](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

<a id="g17"></a>
## G17 — Delegation

**Status: PARTIAL**

**Requirement:** Qualify owner-authorized delegation to eligible validators with exact power and rewards, zero staking-pool commission, preserved vesting restrictions and atomic custody changes.

**Completed work**

- Approved rules credit funded bonded stake to its owner and count self-stake once. Liquid and unbonding funds have no power.
- H+2 delegation changes passed local six-node lifecycle checks; signed RewardBond uses common fee/storage integration.
- Owners bond to a validator with no commission, and a delegation bond has no minimum by design (launch/MAINNET_V1_SPEC.md, Staking; P01_T04_ATTACK_TYPES_2026-11-04).
- Delegated and vesting-locked stake share the validator's 5% duplicate-vote penalty (P01_E04_PENALTIES_2026-09-30; P01_E05_VALUES_1_2026-09-30).
- The staking attack family covers bonds to an unknown validator and unbonding more than is bonded, proven by the CI staking-campaign step (staking.py; node/docs/mainnet/launch-rehearsals.md).

**Evidence**

- `batch-6/integration-followup/APPROVAL.json`
- `batch-6/integration-followup/REPORT.md`
- `batch-6/integration-followup/TEST_RESULTS.json`
- `batch-6/integration-followup/VALIDATION.json`
- `batch-8/implementation/APPROVAL.json`
- `batch-8/implementation/REPORT.md`
- `batch-8/implementation/TEST_RESULTS.json`
- `batch-8/implementation/VALIDATION.json`
- `decision-register/ordinary-runtime-integration/ACCEPTANCE.json`
- `decision-register/ordinary-runtime-integration/APPROVAL.json`
- `decision-register/ordinary-runtime-integration/REPORT.md`
- `decision-register/ordinary-runtime-integration/TEST_RESULTS.json`
- `decision-register/ordinary-runtime-integration/VALIDATION.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Decide the initial validator register (D09-Q02, OPEN in launch/MAINNET_DECISION_REGISTER.json).
- Run the staking family on the staging hosts, at least 3,000 attempts per type (P01_T06_SIMULATION_INPUTS_2026-10-14).
- Run R01 (DGT bonded to the validator) and R06 (bonding, unbonding and claims across 1,000 wallets) on the final candidate (node/docs/mainnet/launch-rehearsals.md).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Qualify owner-authorized delegation to eligible validators with exact power and rewards, zero staking-pool commission, preserved vesting restrictions and atomic custody changes.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** Validator/economics leads and founder lifecycle review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Delegation rules and the shared 5% penalty are approved, and the staking attack family is built. The initial register (D09-Q02), delegation on the staging hosts, R01 and R06 and acceptance under acceptance_profile remain open.

**Decision and record dependencies:** D02-Q01, D02-Q02, D08-Q01, D08-Q02, D08-Q03, D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D11-Q01, D11-Q02, D11-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 343–417](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1033–1093](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

<a id="g18"></a>
## G18 — Undelegation

**Status: PARTIAL**

**Requirement:** Qualify undelegation, maturity, liability settlement and owner withdrawals. Retain locked-principal restrictions and both evidence-age limits; release principal exactly once after all liabilities settle.

**Completed work**

- H+2 unbonding creates owner/validator-specific custody entries.
- Batch 9 locally checks exposure, dual maturity, penalties and one-time owner withdrawal.
- Batch 10 filters durable processed transactions before repeat admission; runtime checks restart and failed writes.
- Revalidated selected liability and withdrawal tests while preserving production guards. The current matrix separates development penalty-profile withdrawals from disabled production/lifecycle withdrawal and missing locked-principal liability qualification.
- Withdrawals work from genesis: an unbond is withdrawable once both evidence age limits plus margins have passed and no penalty on it is unsettled, and locked stake is treated like unlocked stake (P01_E04_PENALTIES_2026-09-30).
- Evidence limits are 14 days (241,920 blocks) with 1-hour (720-block) margins (P01_E05_VALUES_1_2026-09-30, D09-Q03).
- Penalties v1 is built, PN-a to PN-d: the launch configuration requires withdrawals and penalties, and a penalized chain restarts after its incidents are pruned (commit 09c8ce0; node/docs/architecture/penalties-v1.md).

**Evidence**

- `batch-10/REPORT.md`
- `batch-10/TEST_RESULTS.json`
- `batch-10/VALIDATION.json`
- `batch-8/implementation/APPROVAL.json`
- `batch-8/implementation/REPORT.md`
- `batch-8/implementation/TEST_RESULTS.json`
- `batch-8/implementation/VALIDATION.json`
- `batch-9/REPORT.md`
- `batch-9/TEST_RESULTS.json`
- `batch-9/VALIDATION.json`
- `decision-register/ordinary-runtime-integration/ACCEPTANCE.json`
- `decision-register/ordinary-runtime-integration/APPROVAL.json`
- `decision-register/ordinary-runtime-integration/REPORT.md`
- `decision-register/ordinary-runtime-integration/TEST_RESULTS.json`
- `decision-register/ordinary-runtime-integration/VALIDATION.json`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/behavior/REPORT.md`
- `decision-register/native-staging-production-closure/behavior/RESULTS.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Decide the parameter migration rules (D09-Q05, PARTIALLY_APPROVED in launch/MAINNET_DECISION_REGISTER.json).
- Run the early-withdrawal and over-unbond types on the staging hosts, at least 3,000 attempts each (staking.py; P01_T06_SIMULATION_INPUTS_2026-10-14).
- Complete a full 14-day unbonding in the campaign's endurance run (node/docs/mainnet/launch-rehearsals.md, Statistical campaign).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Qualify undelegation, maturity, liability settlement and owner withdrawals. Retain locked-principal restrictions and both evidence-age limits; release principal exactly once after all liabilities settle.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** Validator/economics leads and founder liability review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Withdrawals from genesis, the evidence limits and locked-stake treatment are approved and built in penalties v1. Parameter migration rules (D09-Q05), a full unbonding on the staging hosts and acceptance under acceptance_profile remain open.

**Decision and record dependencies:** D08-Q01, D08-Q02, D08-Q03, D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 343–417](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1033–1093](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1151–1209](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source and saved evidence are checked in decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json. The root-helper change has native local tests; the prior Linux application predates it. Native Hetzner qualification in this queue covers strict CLI startup only. No full native validator staging or production acceptance is claimed.

<a id="g19"></a>
## G19 — Rewards

**Status: PARTIAL**

**Requirement:** Distribute and claim rewards using approved finalized-state eligibility and integer allocation. Reconcile rewards, reserves, fees and supply; prevent duplicate claims after failure or restart.

**Completed work**

- Approved one-finalized-block intervals use parent-state eligibility, exact floor allocation and no staking-pool commission.
- Separate rounding/inactive reserves have no automatic recipient or sweep.
- Signed claim tests cover prewrite failure and lost acknowledgement; atomic issuance integration and actual-engine checks are retained.
- The validator share of issuance is divided every block by voting power, the staking share is paid pro rata to bonded stake and one RewardClaim pays both; fees v1 FE1 to FE3 are done (node/docs/architecture/fees-v1.md; launch/MAINNET_V1_SPEC.md, Rewards).
- Issuance values are approved: 1,000 DRT a block falling linearly to 500, over 17,280-block epochs split 40/30/30 (P01_E05_VALUES_2_2026-09-30; P01_E05_VALUES_3_2026-09-30; launch/GENESIS_FRAMEWORK.md section 1).
- Repeated reward claims are a type in the staking attack family, proven by the CI staking-campaign step (staking.py; node/docs/mainnet/launch-rehearsals.md).

**Evidence**

- `batch-6/APPROVAL.json`
- `batch-6/REPORT.md`
- `batch-6/TEST_RESULTS.json`
- `batch-6/VALIDATION.json`
- `batch-6/claim-recovery/APPROVAL.json`
- `batch-6/claim-recovery/REPORT.md`
- `batch-6/claim-recovery/TEST_RESULTS.json`
- `batch-6/claim-recovery/VALIDATION.json`
- `batch-6/integration-followup/APPROVAL.json`
- `batch-6/integration-followup/REPORT.md`
- `batch-6/integration-followup/TEST_RESULTS.json`
- `batch-6/integration-followup/VALIDATION.json`
- `batch-6/issuance-timing/APPROVAL.json`
- `batch-6/issuance-timing/REPORT.md`
- `batch-6/issuance-timing/TEST_RESULTS.json`
- `batch-6/issuance-timing/VALIDATION.json`
- `decision-register/ordinary-runtime-integration/ACCEPTANCE.json`
- `decision-register/ordinary-runtime-integration/APPROVAL.json`
- `decision-register/ordinary-runtime-integration/REPORT.md`
- `decision-register/ordinary-runtime-integration/TEST_RESULTS.json`
- `decision-register/ordinary-runtime-integration/VALIDATION.json`
- `decision-register/ordinary-signing-implementation/APPROVAL.json`
- `decision-register/ordinary-signing-implementation/REPORT.md`
- `decision-register/ordinary-signing-implementation/TEST_RESULTS.json`
- `decision-register/ordinary-signing-implementation/VALIDATION.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Record the treasury account and its custody (D02-Q02, OPEN in launch/MAINNET_DECISION_REGISTER.json; launch/MAINNET_V1_SPEC.md, Treasury).
- Run the repeated-claim type on the staging hosts, at least 3,000 attempts (P01_T06_SIMULATION_INPUTS_2026-10-14), and accrue and claim rewards over at least 15 epochs in the endurance run and in R01 and R06 (node/docs/mainnet/launch-rehearsals.md).
- Retain the retired legacy rounding defect as diagnostic history; retirement is not an arithmetic repair (launch/DECISIONS_REQUIRED.md, D02).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Distribute and claim rewards using approved finalized-state eligibility and integer allocation. Reconcile rewards, reserves, fees and supply; prevent duplicate claims after failure or restart.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L04: Explicit beneficiary schedules, base-unit totals, approved parameters and deterministic input/output comparison.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** Economics lead, treasury authority and founder accounting review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Reward division, issuance values and the claim path are approved and built, and repeated claims are in the staking attack family. The treasury record (D02-Q02), claims on the staging hosts, R01 and R06 and acceptance under acceptance_profile remain open.

**Decision and record dependencies:** D01-Q01, D01-Q02, D02-Q01, D02-Q02, D03-Q01, D11-Q01, D11-Q02, D11-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 419–533](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1033–1093](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

<a id="g20"></a>
## G20 — Fees

**Status: PARTIAL**

**Requirement:** Implement the approved ordinary and sponsored-recovery fee contracts. Qualify deterministic metering, funding reservations, accepted failures, out-of-gas, refunds, nonces and atomic fee custody without double charges.

**Completed work**

- RF01–RF06 and OF01–OF05 select uDRT fee custody, measured outcomes and zero-charge preacceptance rejection.
- Twelve ordinary actions and sponsored recovery share reservations and atomic settlement. Local runtime acceptance maps 20 requirements to 69 tests.
- Engine/browser tests verify charges, released caps, failures, out-of-gas and restart.
- Fee values are approved: gas price 10 and minimum gas 100,000 make a 1 DRT floor that a basic Send, about 47,600 gas, pays (P01_E05_VALUES_3_2026-09-30, D04-Q01).
- Every transaction fee is burned at the end of its block (P01_E05_DRT_SUPPLY_2026-10-10; node/docs/architecture/fees-v1.md).
- The 0.1 to 10 DRT range is a genesis bound, and the node refuses a fee-profile proposal outside it (P01_E05_FEE_RANGE_2026-10-02; node/docs/architecture/production-activation-v1.md, A6 done).

**Evidence**

- `decision-register/engine-wallet-qualification/ACCEPTANCE.json`
- `decision-register/engine-wallet-qualification/APPROVAL.json`
- `decision-register/engine-wallet-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/engine-wallet-qualification/REPORT.md`
- `decision-register/engine-wallet-qualification/TEST_RESULTS.json`
- `decision-register/engine-wallet-qualification/VALIDATION.json`
- `decision-register/gate-closure-implementation/engine-runtime/EVIDENCE_DIGESTS.json`
- `decision-register/gate-closure-implementation/engine-runtime/REPORT.md`
- `decision-register/gate-closure-implementation/engine-runtime/RESULTS.json`
- `decision-register/ordinary-fee-implementation/APPROVAL.json`
- `decision-register/ordinary-fee-implementation/REPORT.md`
- `decision-register/ordinary-fee-implementation/TEST_RESULTS.json`
- `decision-register/ordinary-fee-implementation/VALIDATION.json`
- `decision-register/ordinary-runtime-integration/ACCEPTANCE.json`
- `decision-register/ordinary-runtime-integration/APPROVAL.json`
- `decision-register/ordinary-runtime-integration/REPORT.md`
- `decision-register/ordinary-runtime-integration/TEST_RESULTS.json`
- `decision-register/ordinary-runtime-integration/VALIDATION.json`
- `decision-register/recovery-fee-implementation/ACCEPTANCE_STATUS.json`
- `decision-register/recovery-fee-implementation/APPROVAL.json`
- `decision-register/recovery-fee-implementation/REPORT.md`
- `decision-register/recovery-fee-implementation/TEST_RESULTS.json`
- `decision-register/recovery-fee-implementation/VALIDATION.json`
- `decision-register/recovery-fee-storage/ACCEPTANCE.json`
- `decision-register/recovery-fee-storage/VALIDATION.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Confirm the capacity limits in T05, at least 180 basic Sends a block for 30 minutes, which can send a value back for a new approval (P01_E05_VALUES_4_2026-10-02; P01_T06_T05_CAPACITY_RUN_2026-11-10). T05 is scheduled for 23 November 2026 (P01_T06_R03_T05_RESCHEDULE_2026-11-19); no T05 result is in the repository.
- Run the fee-cap and over-balance types on the staging hosts, at least 3,000 attempts each (attacks.py; P01_T06_SIMULATION_INPUTS_2026-10-14).
- Reconcile fees against burns in R01 and R06 on the final candidate (reconcile.py; node/docs/mainnet/launch-rehearsals.md).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Implement the approved ordinary and sponsored-recovery fee contracts. Qualify deterministic metering, funding reservations, accepted failures, out-of-gas, refunds, nonces and atomic fee custody without double charges.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** Runtime/economics leads and founder fee review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Fee values, the fee burn and the governed range are approved and built (A6). The capacity check of the limits (T05), fee cases on the staging hosts, R06 and acceptance under acceptance_profile remain open.

**Decision and record dependencies:** D04-Q01, D04-Q02, D05-Q01, D05-Q02, D08-Q01, D08-Q02, D08-Q03, D10-Q01, D10-Q02, D10-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 419–533](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 803–857](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1033–1093](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

<a id="g21"></a>
## G21 — Slashing

**Status: PARTIAL**

**Requirement:** Define and qualify fault detection, evidence validation, jailing, penalties, repeat-fault treatment, reinstatement and penalty custody. Preserve historical liability and supply through key changes and withdrawals.

**Completed work**

- Batch 9 records historical principal exposure and schedules removal/penalty settlement at H+2.
- Twenty-two new local tests cover old keys, repeated evidence, custody, authorization, conservation and recovery.
- Revalidated existing bridge evidence and liability tests. Source review locates the coverage gap across engine attribution, bridge facts and application settlement; no fault policy or synthetic penalty was promoted to production.
- Penalties are approved: a validator's first duplicate vote deducts 5% from all stake bonded to it, removes it for good and moves the DGT to a permanent escrow; light-client attacks are recorded only (P01_E04_PENALTIES_2026-09-30; P01_E05_VALUES_1_2026-09-30).
- Evidence no longer halts the chain (#262; node/docs/mainnet/e04-requirement-triage.md, gap 1, CONS-002 DONE).
- Penalties v1 is built, PN-a to PN-d: locked stake is penalized like unlocked stake, there is no lifetime cap and a penalized chain restarts after its incidents are pruned (commit 09c8ce0; node/docs/architecture/penalties-v1.md).

**Evidence**

- `batch-10/REPORT.md`
- `batch-10/TEST_RESULTS.json`
- `batch-10/VALIDATION.json`
- `batch-8/implementation/APPROVAL.json`
- `batch-8/implementation/REPORT.md`
- `batch-8/implementation/TEST_RESULTS.json`
- `batch-8/implementation/VALIDATION.json`
- `batch-9/REPORT.md`
- `batch-9/TEST_RESULTS.json`
- `batch-9/VALIDATION.json`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/behavior/REPORT.md`
- `decision-register/native-staging-production-closure/behavior/RESULTS.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Decide the parameter migration rules (D09-Q05, PARTIALLY_APPROVED in launch/MAINNET_DECISION_REGISTER.json).
- Run R05's check that a second copy of the validator key at another address cannot reach the network (node/docs/mainnet/launch-rehearsals.md, One validator).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Define and qualify fault detection, evidence validation, jailing, penalties, repeat-fault treatment, reinstatement and penalty custody. Preserve historical liability and supply through key changes and withdrawals.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** Consensus/economics leads and founder evidence review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The double-sign rule, the 5% rate and the escrow are approved, and penalties v1 is built. No duplicate vote has been penalized on a network, parameter migration (D09-Q05) is open, and acceptance under acceptance_profile remains.

**Decision and record dependencies:** D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D11-Q01, D11-Q02, D11-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 343–417](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1151–1209](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source and saved evidence are checked in decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json. The root-helper change has native local tests; the prior Linux application predates it. Native Hetzner qualification in this queue covers strict CLI startup only. No full native validator staging or production acceptance is claimed.

<a id="g22"></a>
## G22 — Governance

**Status: PARTIAL**

**Requirement:** Qualify the full governance proposal, voting, tally, execution and recovery lifecycle. Enforce approved bonded-stake eligibility, common snapshots, thresholds, deposits, timelocks, parameter bounds and emergency authority.

**Completed work**

- Five original governance failures were resolved locally. Persisted vote enumeration, overflow checks and repeated-hook behavior have regression evidence.
- Bonded-stake-only voting is approved and implemented; liquid DGT gives zero power.
- Recorded the user-approved partial D11-Q03 emergency policy and implemented development freeze/resume control. Production authority membership, quorum, timing and automatic-transition policy remain unset.
- Recorded explicit approval of six additional D11-Q03 recommendations: three-of-five independent custodians, measured height-based timing, continued mandatory transitions, fresh resume evidence, candidate-specific upgrade clearance and separate full-halt recovery.
- Implemented the approved emergency policy structure with explicit development inputs. Freeze and resume use distinct three-of-five keys. Resume preserves the upgrade hold; activation needs separate exact-plan clearance.
- Governance values are approved: quorum 3,340 bps, approval 5,000 bps, veto 3,340 bps, 120,960-block deposit and voting periods and a 34,560-block timelock (D11-Q02, launch/approvals/P01_E05_VALUES_1_2026-09-30.json); governance and root-control size bounds follow (launch/approvals/P01_E05_VALUES_4_2026-10-02.json).
- Production root controls are required and built: upgrade schema 2 and handover v2 with anchored windows (node/docs/architecture/production-activation-v1.md, A3 and A4; launch/approvals/P01_E05_ROOT_CONTROLS_2026-10-01.json). Five root kits are held by five people, any three acting, and kit replacement is built (launch/approvals/P01_E05_ROOT_KEY_HOLDERS_2026-10-07.json; launch/GENESIS_FRAMEWORK.md section 7).
- The governance attack family (five types) runs in CI under the refusal rules of launch/approvals/P01_T04_ATTACK_TYPES_2026-11-04.json and P01_T04_LATE_VOTES_2026-11-05.json (node/docs/mainnet/launch-rehearsals.md; .github/workflows/host-install.yml governance-campaign); governance reconciliation closed as E04 gap 12 (node/docs/mainnet/e04-requirement-triage.md).

**Evidence**

- `batch-5/BATCH_5_REPORT.md`
- `batch-5/TEST_RESULTS.json`
- `batch-5/VALIDATION.json`
- `batch-5/eligibility-followup/APPROVAL.json`
- `batch-5/eligibility-followup/REPORT.md`
- `batch-5/eligibility-followup/TEST_RESULTS.json`
- `batch-5/eligibility-followup/VALIDATION.json`
- `decision-register/launch-preparation-workstreams/security/REPORT.md`
- `decision-register/launch-preparation-workstreams/security/RESULTS.json`
- `decision-register/emergency-transaction-freeze/REPORT.md`
- `decision-register/emergency-transaction-freeze/RESULTS.json`
- `decision-register/emergency-transaction-freeze/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-transaction-freeze/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-transaction-freeze/policy/APPROVAL.json`
- `decision-register/emergency-transaction-freeze/policy/DECISION_AMENDMENT.json`
- `decision-register/emergency-transaction-freeze/policy/POLICY_CONTRACT.md`
- `decision-register/emergency-transaction-freeze/integration/REPORT.md`
- `decision-register/emergency-release-staging/REPORT.md`
- `decision-register/emergency-release-staging/RESULTS.json`
- `decision-register/emergency-release-staging/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-release-staging/policy/APPROVAL.json`
- `decision-register/emergency-release-staging/policy/DECISION_AMENDMENT.json`
- `decision-register/emergency-release-staging/policy/CURRENT_APPROVAL_STATUS.md`
- `decision-register/emergency-upgrade-execution/REPORT.md`
- `decision-register/emergency-upgrade-execution/RESULTS.json`
- `decision-register/emergency-upgrade-execution/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-upgrade-execution/emergency/RESULTS.json`
- `decision-register/emergency-upgrade-execution/upgrade/RESULTS.json`
- `decision-register/emergency-upgrade-execution/custody/REPORT.md`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Close the open parts of D11-Q01 and D11-Q03 (launch/MAINNET_DECISION_REGISTER.json).
- Confirm the four other kit holders and check the custody packets (launch/GENESIS_FRAMEWORK.md section 6, steps 2 to 4).
- Run the three vote attacks on the staging hosts (launch/approvals/P01_T04_ATTACK_TYPES_2026-11-04.json) and the simulation runs on the final candidate (node/docs/mainnet/launch-rehearsals.md).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Qualify the full governance proposal, voting, tally, execution and recovery lifecycle. Enforce approved bonded-stake eligibility, common snapshots, thresholds, deposits, timelocks, parameter bounds and emergency authority.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L04: Explicit beneficiary schedules, base-unit totals, approved parameters and deterministic input/output comparison.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** Governance/economics leads and founder governance review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Governance values, production root controls and kit replacement are approved and built; governance attacks run in CI. D11-Q01 and D11-Q03 stay partially approved, the four other kit holders are unconfirmed, and the vote attacks on the staging hosts and acceptance remain open.

**Decision and record dependencies:** D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D11-Q01, D11-Q02, D11-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 273–341](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1033–1093](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1151–1209](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source is pinned in decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json. New Rust implementation has local executable evidence. Prior Linux/native artifacts precede these changes. Production and G35 acceptance remain open.

<a id="g23"></a>
## G23 — Treasury controls

**Status: PARTIAL**

**Requirement:** Define and enforce treasury receipt, custody and spending authority. Qualify authorized and rejected actions, conservation, audit records, replay protection and recovery.

**Completed work**

- Issuance integration places treasury allocation in explicit custody without granting recipient or sweep authority.
- Treasury record packet and custody procedures identify required fields and acceptance evidence.
- Maintained root module now has checked signing and an action/sequence coordinator; production consumers remain absent.
- Treasury spending is POST MAINNET; Mainnet v1 launches with the current build only (D07-Q01, launch/approvals/P01_E04_POLICY_2026-09-29.json; launch/MAINNET_EXECUTION_PLAN.md).
- Genesis holds a publicly listed treasury account of the founder's, and tokens leave it only by visible on-chain transfers (launch/approvals/P01_E05_SOLO_LAUNCH_2026-10-03.json).
- The root kits control the chain, not funds; the treasury keys move out of the kits into the founder's own custody (launch/approvals/P01_E05_ROOT_KEY_HOLDERS_2026-10-07.json).

**Evidence**

- `batch-6/issuance-timing/APPROVAL.json`
- `batch-6/issuance-timing/REPORT.md`
- `batch-6/issuance-timing/TEST_RESULTS.json`
- `batch-6/issuance-timing/VALIDATION.json`
- `decision-register/gate-closure-implementation/root/REPORT.md`
- `decision-register/gate-closure-implementation/root/RESULTS.json`
- `decision-register/parallel-tracks-20260912/track-2/EVIDENCE_MANIFEST.json`
- `decision-register/parallel-tracks-20260912/track-2/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-2/TEST_RESULTS.json`
- `decision-register/parallel-tracks-20260912/track-4/EVIDENCE_MANIFEST.json`
- `decision-register/parallel-tracks-20260912/track-4/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-4/TEST_RESULTS.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Record D02-Q02: the treasury reward recipient account and its custody (launch/GENESIS_FRAMEWORK.md section 7; launch/E05_INTAKE.md).
- Decide where the founder keeps the bucket and treasury keys (launch/GENESIS_FRAMEWORK.md section 7).
- Qualify treasury receipt, conservation and audit records on the final candidate, as the requirement asks.
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Define and enforce treasury receipt, custody and spending authority. Qualify authorized and rejected actions, conservation, audit records, replay protection and recovery.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L01: Verified preparable fields; approved input policy and role assignments. Final candidate, production-key and genesis bindings remain pending until L11-L13.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.
- L10: Explicit ceremony authorization, public key validation, custody roles and recovery procedures. Never export private material.

**Acceptance authority:** Treasury authority, custodians and founder control review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Treasury spending is POST MAINNET (D07-Q01) and the treasury account is the founder's, publicly listed. D02-Q02, the treasury reward recipient and custody record, and where the founder keeps the treasury keys remain open.

**Decision and record dependencies:** D02-Q01, D02-Q02, D05-Q01, D05-Q02, D10-Q01, D10-Q02, D10-Q03, D11-Q01, D11-Q02, D11-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 419–533](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1151–1209](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Use saved package source and executable hashes for credited results. The active implementation tree has later changes; SOURCE_DRIFT.json records the inspected differences. Changed source needs new qualification.

<a id="g24"></a>
## G24 — Upgrade procedure

**Status: PARTIAL**

**Requirement:** Qualify a controlled RC1-to-RC2 upgrade with reviewed state migration and recovery. Test late/missing validators, old RPC nodes, wallet activity, rollback compatibility and the post-upgrade economic lifecycle.

**Completed work**

- Same-version executable replacement and original-path restoration preserve receipts and continued blocks.
- Release tooling defines a transition contract and rejects seven invalid transition cases, including migration.
- Maintained root action coordinator prepares an authorization boundary but has no actual upgrade consumer.
- The selected application storage features were compared with the legacy build. LZ 4-only fresh genesis/restart passed; loss of inherited Snappy support is now recorded explicitly.
- Restored explicit LZ4+Snappy features without legacy core/PQC implementations. Two actual compressed-SST tests passed with WAL disabled, two Storage::open reopens,256 intact records and unchanged SST bytes; all 30 existing selected storage tests also passed. New native consensus restart passed.
- Passed two actual Linux LZ4/Snappy compressed-SST reopen tests and 30 storage library tests using the exact fresh application-build native archives. Added a development pending-upgrade intent recorder. No upgrade or halt executes.
- Mapped future root action state, immutable receipts and replay sequences to the actual synchronous chain commit and recovery paths. Prepared concrete priority/cancellation/resume proposals; no operational consumer or production upgrade was enabled.
- Implemented a persistent upgrade hold set by freeze. Resume does not clear that hold. No production upgrade activation consumer exists; upgrade execution and hold-release qualification remain open.
- Inspected actual upgrade paths and confirmed that no binary or state-migration executor exists. Prepared a chain-atomic executor design, freeze/hold guard location and sixteen proposed acceptance cases. No synthetic version-only activation was added.
- Implemented signed admission, activation and cancellation with a real nonempty emergency-receipt index migration. State and migration writes share the consensus database batch. Actual signatures, query use, replay, failure and restart checks passed.
- Upgrade schema 2 and handover v2 are built with anchored windows (node/docs/architecture/production-activation-v1.md, A3); the 120,960-block notice applies to both (launch/approvals/P01_E05_UPGRADE_NOTICE_2026-10-01.json).
- A production node now starts on a later release after a handover (launch/approvals/P01_E05_LATER_RELEASE_START_2026-10-28.json; node/docs/architecture/later-release-start.md).
- The T8 upgrade drill runs in CI: RC1 to RC2 with the receipt-index migration signed three of five, a pre-activation cancel, a late sentry and a return handover (node/docs/mainnet/launch-rehearsals.md, T8; .github/workflows/host-install.yml upgrade-drill; launch/approvals/P01_T06_UPGRADE_DRILL_2026-10-28.json).

**Evidence**

- `decision-register/gate-closure-implementation/root/REPORT.md`
- `decision-register/gate-closure-implementation/root/RESULTS.json`
- `decision-register/launch-preparation-workstreams/operations/REPORT.md`
- `decision-register/launch-preparation-workstreams/operations/RESULTS.json`
- `decision-register/launch-preparation-workstreams/operations/evidence/ENGINE_OPERATIONS.json`
- `decision-register/launch-preparation-workstreams/release/EVIDENCE_DIGESTS.json`
- `decision-register/launch-preparation-workstreams/release/REPORT.md`
- `decision-register/launch-preparation-workstreams/release/RESULTS.json`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/rust/REPORT.md`
- `decision-register/production-profile-finalization/REPORT.md`
- `decision-register/production-profile-finalization/RESULTS.json`
- `decision-register/production-profile-finalization/EVIDENCE_DIGESTS.json`
- `decision-register/production-profile-finalization/evidence/SOURCE_CHECK.json`
- `decision-register/production-profile-finalization/storage/RESULTS.json`
- `decision-register/production-profile-finalization/storage/fresh-native-archives.json`
- `decision-register/production-profile-finalization/integration/native01/RUNTIME.json`
- `decision-register/linux-release-authority-qualification/REPORT.md`
- `decision-register/linux-release-authority-qualification/RESULTS.json`
- `decision-register/linux-release-authority-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/linux-release-authority-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/linux-release-authority-qualification/linux/REPORT.md`
- `decision-register/linux-release-authority-qualification/linux/RESULTS.json`
- `decision-register/linux-release-authority-qualification/root/REPORT.md`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/root/INTEGRATION_CONTRACT.md`
- `decision-register/native-staging-production-closure/root/RESULTS.json`
- `decision-register/native-staging-production-closure/decisions/DECISION_REQUESTS.md`
- `decision-register/emergency-transaction-freeze/REPORT.md`
- `decision-register/emergency-transaction-freeze/RESULTS.json`
- `decision-register/emergency-transaction-freeze/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-transaction-freeze/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-transaction-freeze/state/REPORT.md`
- `decision-register/emergency-transaction-freeze/integration/REPORT.md`
- `decision-register/emergency-transaction-freeze/review/REVIEW.md`
- `decision-register/emergency-release-staging/REPORT.md`
- `decision-register/emergency-release-staging/RESULTS.json`
- `decision-register/emergency-release-staging/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-release-staging/upgrade/EXECUTOR_DESIGN.md`
- `decision-register/emergency-release-staging/upgrade/ACCEPTANCE_MATRIX.md`
- `decision-register/emergency-release-staging/upgrade/RESULTS.json`
- `decision-register/emergency-upgrade-execution/REPORT.md`
- `decision-register/emergency-upgrade-execution/RESULTS.json`
- `decision-register/emergency-upgrade-execution/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-upgrade-execution/upgrade/REPORT.md`
- `decision-register/emergency-upgrade-execution/consensus/REPORT.md`
- `decision-register/emergency-upgrade-execution/integration/RESULTS.json`
- `decision-register/emergency-upgrade-execution/review/REVIEW.md`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Run R04, the production upgrade, on the final candidate on the production hosts (node/docs/mainnet/launch-rehearsals.md; launch/GENESIS_FRAMEWORK.md section 6, step 7).
- Check missing validators, old RPC nodes and wallet activity across the switch, as the requirement asks.
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Qualify a controlled RC1-to-RC2 upgrade with reviewed state migration and recovery. Test late/missing validators, old RPC nodes, wallet activity, rollback compatibility and the post-upgrade economic lifecycle.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L06: Signer exclusivity, backup epoch, anti-double-sign state, state compatibility and reviewed source/target upgrade pair.

**Acceptance authority:** Release lead, operators and founder migration review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Upgrade schema 2, handover v2, the later-release start and the T8 drill are built and run in CI. No handover has run on a real host, RC2 is a rehearsal variant only, and R04 on the final candidate and acceptance remain open.

**Decision and record dependencies:** D10-Q01, D10-Q02, D10-Q03, D11-Q01, D11-Q02, D11-Q03, D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 1211–1295](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1515–1553](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source is pinned in decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json. New Rust implementation has local executable evidence. Prior Linux/native artifacts precede these changes. Production and G35 acceptance remain open.

<a id="g25"></a>
## G25 — RPC stability

**Status: PARTIAL**

**Requirement:** Qualify stable production RPC service and correct committed-state interfaces under load, interruption, reconnect, restart and upgrade. Verify endpoint trust, receipts and applicable client proofs.

**Completed work**

- Native and browser modules exercise actual engine RPC with matching receipt fields on four endpoints and restart persistence.
- The earlier TCP RPC compatibility run passed 154 assertions and six transport checks.
- SDK queries distinguish committed state from provisional admission.
- Implemented bounded private Unix RPC dispatch and a separate Hyper HTTP/1 adapter. Four actual engines passed 154 consensus/RPC assertions plus six transport checks. Default and prior-profile tests passed. Unsupported WebSocket and other omitted interface routes remain explicit.
- The Linux service run exercised the native CLI through the actual engine TCP RPC. The byte-forwarding test adapter did not synthesize chain results. Thirty-six service checks passed; the newer IPC/Hyper Linux service profile remains untested.
- The selected IPC engine, tagged bridge, Hyper adapter and HTTP-only ordinary client passed combined native and x86_64 process runs. The supervisor uses explicit builtin hashes without OpenSSL hash fallback.
- Exercised the selected Linux IPC/HTTP path as installed systemd services with the packaged Linux CLI. Verified committed receipts and restart behavior. No public production endpoint, hosted wallet or capacity target was qualified.
- Reviewed required proof/snapshot and interface dispositions. Explicit unavailable interfaces remain recorded; native CLI startup does not qualify public RPC or committed-state proofs.
- The pinned engine, bridge, application, adapter and strict client completed native private-network submission, commitment, receipt, control and restart checks.
- Added emergency receipt lookup by digest through the process interface. Queries return chain, genesis, height and application hash. Local tests verify index creation, lookup, later maintenance and changed-history refusal.
- D07-Q01 fixes the client interface as the socket allowlist over the client channel and loopback, with no gRPC (launch/MAINNET_DECISION_REGISTER.json); the SDK and CLI reach nodes over the post-quantum client channel and a local gateway replaces public HTTPS (E04 gap 19, closed; node/docs/architecture/client-channel-v1.md).
- With two seats the sentry serves the client channel and the status page (launch/approvals/P01_E05_TWO_SEATS_2026-10-11.json); the status page takes at most 2 connections per address (launch/approvals/P01_T04_ATTACK_DECISIONS_2026-11-04.json) and the host firewall leaves public listeners untracked (launch/approvals/P01_E02_FIREWALL_UNTRACKED_PUBLIC_2026-11-11.json).
- The endpoint and RPC attack family and the flood family run in CI (node/docs/mainnet/launch-rehearsals.md; .github/workflows/host-install.yml endpoint-campaign and flood-campaign).

**Evidence**

- `decision-register/engine-wallet-qualification/ACCEPTANCE.json`
- `decision-register/engine-wallet-qualification/APPROVAL.json`
- `decision-register/engine-wallet-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/engine-wallet-qualification/REPORT.md`
- `decision-register/engine-wallet-qualification/TEST_RESULTS.json`
- `decision-register/engine-wallet-qualification/VALIDATION.json`
- `decision-register/gate-closure-implementation/engine-runtime/EVIDENCE_DIGESTS.json`
- `decision-register/gate-closure-implementation/engine-runtime/REPORT.md`
- `decision-register/gate-closure-implementation/engine-runtime/RESULTS.json`
- `decision-register/gate-closure-implementation/engine-runtime/evidence/ENGINE_RUNTIME.json`
- `decision-register/gate-closure-implementation/pqc/CANDIDATE.json`
- `decision-register/gate-closure-implementation/pqc/REPORT.md`
- `decision-register/gate-closure-implementation/pqc/TEST_RESULTS.json`
- `decision-register/ordinary-client-compatibility/ACCEPTANCE.json`
- `decision-register/ordinary-client-compatibility/APPROVAL.json`
- `decision-register/ordinary-client-compatibility/REPORT.md`
- `decision-register/ordinary-client-compatibility/TEST_RESULTS.json`
- `decision-register/ordinary-client-compatibility/VALIDATION.json`
- `decision-register/pqc-build-boundary/ACCEPTANCE.json`
- `decision-register/pqc-build-boundary/EVIDENCE_DIGESTS.json`
- `decision-register/pqc-build-boundary/REPORT.md`
- `decision-register/pqc-build-boundary/TEST_RESULTS.json`
- `decision-register/pqc-build-boundary/VALIDATION.json`
- `decision-register/production-integration/pqc/QUALIFICATION.json`
- `decision-register/production-integration/pqc/PQC_IMPLEMENTATION_REPORT.md`
- `decision-register/production-integration/pqc/http-adapter/RESULTS.json`
- `decision-register/production-integration/pqc/ipc-runtime/RESULTS.json`
- `decision-register/production-integration/linux/retry/RESULTS.json`
- `decision-register/production-integration/linux/retry/evidence/LINUX_SYSTEMD_QUALIFICATION.json`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/integration/RESULTS.json`
- `decision-register/production-boundary-qualification/sdk/RESULTS.json`
- `decision-register/linux-release-authority-qualification/REPORT.md`
- `decision-register/linux-release-authority-qualification/RESULTS.json`
- `decision-register/linux-release-authority-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/linux-release-authority-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/linux-release-authority-qualification/services/REPORT.md`
- `decision-register/linux-release-authority-qualification/services/RESULTS.json`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/behavior/REPORT.md`
- `decision-register/native-staging-production-closure/decisions/DECISION_REQUESTS.md`
- `decision-register/emergency-release-staging/REPORT.md`
- `decision-register/emergency-release-staging/RESULTS.json`
- `decision-register/emergency-release-staging/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-release-staging/native/REPORT.md`
- `decision-register/emergency-release-staging/native/RESULTS.json`
- `decision-register/emergency-release-staging/review/NATIVE_TOOL_REVIEW.md`
- `decision-register/emergency-release-staging/review/VALIDATION.json`
- `decision-register/emergency-upgrade-execution/REPORT.md`
- `decision-register/emergency-upgrade-execution/RESULTS.json`
- `decision-register/emergency-upgrade-execution/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-upgrade-execution/consensus/REPORT.md`
- `decision-register/emergency-upgrade-execution/integration/RESULTS.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Run the R03 floods against the staging sentry at the production queue bound (launch/approvals/P01_T06_R03_LOAD_MACHINES_RUN_2026-11-10.json).
- Measure response time and endpoint lag under load, outage, reconnect and upgrade in the simulation runs on the final candidate (node/docs/mainnet/launch-rehearsals.md).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Qualify stable production RPC service and correct committed-state interfaces under load, interruption, reconnect, restart and upgrade. Verify endpoint trust, receipts and applicable client proofs.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L05: Host identities, configuration digests, restricted services, backup/restore proof and alert delivery acknowledgement.
- L08: Controlled staging measurements; approved limits and recovery objectives; no conversion of component rates into TPS.

**Acceptance authority:** RPC/SRE leads and founder client review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The client channel, per-address bounds and the endpoint and flood attacks are built and run in CI. The R03 floods on the staging hosts have not run (last moved by P01_T06_R03_T05_RESCHEDULE_2026-11-19); load, outage and upgrade checks and acceptance remain open.

**Decision and record dependencies:** D06-Q01, D06-Q02, D10-Q01, D10-Q02, D10-Q03, D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 273–341](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 803–951](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1095–1149](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source is pinned in decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json. New Rust implementation has local executable evidence. Prior Linux/native artifacts precede these changes. Production and G35 acceptance remain open.

<a id="g26"></a>
## G26 — Load capacity

**Status: PARTIAL**

**Requirement:** Measure safe sustained and peak committed transaction capacity, block utilization, propagation, mempool behavior, RPC latency and resource use on the frozen production-equivalent network. Set limits from observed saturation and recovery.

**Completed work**

- Batch 4 retained separate debug and optimized admission measurements without changing timing limits.
- Performance preparation measured seven components in 35 batches; all 3,500 operations passed correctness checks. Ten result-validator tests passed.
- Capacity starting values are approved: an admission queue of 2,000 transactions, 10,000,000 bytes and 2,000 signature checks, and an engine mempool of 2,100 transactions (launch/approvals/P01_E05_QUEUE_BOUNDS_2026-10-10.json; P01_E05_CAPACITY_VALUES_2026-10-10.json).
- The T05 target and method are approved: at least 180 basic Sends a block held for 30 minutes with nothing lost, in rate steps up to 240, on the two 4 GB hosts with a 3 GiB node limit (launch/approvals/P01_T06_T05_CAPACITY_RUN_2026-11-10.json; P01_T06_R03_T05_WITHIN_HETZNER_LIMITS_2026-11-13.json; P01_E05_TWO_SEATS_2026-10-11.json).
- The stepped load run, its per-step verdict, memory and CPU from the monitor history and the results summary are built (commits 63586ee, 4fadeba, 73d6a4a; launch/approvals/P01_T06_T05_RESOURCE_READING_2026-11-13.json; P01_T06_T05_CAPACITY_RESULTS_PATH_2026-11-17.json).

**Evidence**

- `batch-4/BATCH_4_REPORT.md`
- `batch-4/TEST_RESULTS.json`
- `batch-4/VALIDATION.json`
- `decision-register/launch-preparation-workstreams/performance/REPORT.md`
- `decision-register/launch-preparation-workstreams/performance/RESULTS.json`
- `decision-register/launch-preparation-workstreams/performance/TEST_RESULTS.json`
- `decision-register/launch-preparation-workstreams/performance/VALIDATION.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Run T05 on the staging hosts and publish its summary (staging.t05.capacity, still planned in launch/simulations/dashboard.json).
- Send any measured value that differs from the approved basis to a new approval (launch/approvals/P01_T06_T05_CAPACITY_RUN_2026-11-10.json).
- Run R06's load windows, full capacity for 1 hour and half capacity for 6 hours, on the final candidate (node/docs/mainnet/launch-rehearsals.md).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Measure safe sustained and peak committed transaction capacity, block utilization, propagation, mempool behavior, RPC latency and resource use on the frozen production-equivalent network. Set limits from observed saturation and recovery.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L08: Controlled staging measurements; approved limits and recovery objectives; no conversion of component rates into TPS.

**Acceptance authority:** Performance lead and founder capacity review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Capacity values, the 180-Sends target, the stepped method and its results path are approved and built. T05 has not run: its window moved three times, last to 23 November (P01_T06_R03_T05_RESCHEDULE_2026-11-19), and no T05 result is recorded.

**Decision and record dependencies:** D06-Q01, D06-Q02, D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 1095–1149](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1593–1649](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

<a id="g27"></a>
## G27 — Monitoring

**Status: PARTIAL**

**Requirement:** Deploy monitoring for every required consensus, validator, transaction, accounting, governance, resource and RPC measurement. Verify accurate collection, retention, dashboards and independent monitoring-service health.

**Completed work**

- Infrastructure review and draft runbook identify required monitoring controls.
- Runbook tooling checks fifteen ordered steps and all 23 prerequisite edges.
- Local engine and operations evidence records height, receipts, state and restart observations.
- Mapped the disabled embedded metrics listener to the still-required monitoring deliverable. Omitting the listener does not waive production telemetry coverage or select a replacement interface.
- Metrics are built without a listener, inside G35: the engine and application write the approved core set as Prometheus text files (node/docs/architecture/metrics-v1.md; metric set P01_E05_METRIC_SET_2026-10-10).
- The monitor job (monitoring v1) reads them every minute, keeps 396 days of history uploaded encrypted, and pushes heartbeats outbound; its services are approved (P01_E05_MONITORING_SERVICES_2026-10-12).

**Evidence**

- `decision-register/gate-closure-implementation/pqc/CANDIDATE.json`
- `decision-register/gate-closure-implementation/pqc/REPORT.md`
- `decision-register/gate-closure-implementation/pqc/TEST_RESULTS.json`
- `decision-register/launch-preparation-workstreams/operations/REPORT.md`
- `decision-register/launch-preparation-workstreams/operations/RESULTS.json`
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json`
- `decision-register/launch-preparation-workstreams/runbook/REPORT.md`
- `decision-register/launch-preparation-workstreams/runbook/RESULTS.json`
- `decision-register/parallel-tracks-20260912/track-4/EVIDENCE_MANIFEST.json`
- `decision-register/parallel-tracks-20260912/track-4/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-4/TEST_RESULTS.json`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/behavior/REPORT.md`
- `decision-register/native-staging-production-closure/decisions/DECISION_REQUESTS.md`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Install the monitor settings on the production hosts and run the staging campaign with them (phase 2).
- Name the backup person (D12-Q02 escalation).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Deploy monitoring for every required consensus, validator, transaction, accounting, governance, resource and RPC measurement. Verify accurate collection, retention, dashboards and independent monitoring-service health.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L05: Host identities, configuration digests, restricted services, backup/restore proof and alert delivery acknowledgement.
- L08: Controlled staging measurements; approved limits and recovery objectives; no conversion of component rates into TPS.

**Acceptance authority:** SRE lead and founder operations review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Metrics and the monitor job are built and approved, with no listener. Operation on the production hosts, the backup person and acceptance under the acceptance profile remain open.

**Decision and record dependencies:** D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 859–951](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source and saved evidence are checked in decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json. The root-helper change has native local tests; the prior Linux application predates it. Native Hetzner qualification in this queue covers strict CLI startup only. No full native validator staging or production acceptance is claimed.

<a id="g28"></a>
## G28 — Alerting

**Status: PARTIAL**

**Requirement:** Deliver actionable alerts for every required halt, outage, supply, staking, governance, signature-failure and restart-loop condition. Verify receipt, acknowledgement, escalation and monitoring-service failure detection.

**Completed work**

- Runbook preparation defines alert verification and communication fields.
- Historical infrastructure and service preflight evidence is retained; no live alert acceptance is claimed.
- The alert rules and severities are approved (P01_E05_ALERT_RULES_2026-10-10) and the routing (P01_E05_ALERT_ROUTING_2026-10-14): an ntfy.sh topic with a secret name for every alert, and a Healthchecks.io failure URL that e-mails the backup person for an unacknowledged severity 1 alert.
- Delivery is built in the monitor job, outbound through curl so no release binary carries TLS (G35), and exercised by the CI monitor drill and the fault-alert drill (fault_alerts.py).

**Evidence**

- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json`
- `decision-register/launch-preparation-workstreams/runbook/REPORT.md`
- `decision-register/launch-preparation-workstreams/runbook/RESULTS.json`
- `decision-register/parallel-tracks-20260912/track-4/EVIDENCE_MANIFEST.json`
- `decision-register/parallel-tracks-20260912/track-4/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-4/TEST_RESULTS.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Name the backup person and test the escalation once.
- Exercise the alerts on the staging hosts (campaign.faults.alerts: 30 partitions and host losses, 3 heavy faults).
- Decide the validator-isolated alert (launch/proposals/T06_SENTRY_WATCH_2026-11-28.md).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Deliver actionable alerts for every required halt, outage, supply, staking, governance, signature-failure and restart-loop condition. Verify receipt, acknowledgement, escalation and monitoring-service failure detection.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L05: Host identities, configuration digests, restricted services, backup/restore proof and alert delivery acknowledgement.
- L08: Controlled staging measurements; approved limits and recovery objectives; no conversion of component rates into TPS.

**Acceptance authority:** SRE/on-call lead and founder operations review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Thresholds, routing and delivery are approved and built, and exercised in CI. The backup person, delivery on the staging hosts, and the proposed validator-isolated rule remain open.

**Decision and record dependencies:** D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 859–951](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

<a id="g29"></a>
## G29 — Backup procedures

**Status: PARTIAL**

**Requirement:** Create documented production snapshot and backup procedures. Verify consistent application/consensus/signer backups, retention, protected off-host storage and successful restoration against approved recovery objectives.

**Completed work**

- Stopped local backup restored 79 files and retained exact state and receipts across four validators.
- Recovery and release contracts require backup verification and signing-state continuity before replacement.
- Backup policy approved (D12-Q02): daily snapshots, encrypted, copied to a second provider; signing state never restored (P01_E05_DISASTER_RECOVERY_2026-10-07, P01_E05_RESTORE_2026-10-08).
- Built: the sentry's backup job and the restore path with the restore drill in CI (node/docs/architecture/disaster-recovery-v1.md); a replacement validator's signing state is set at the halt height by the signing guard (#134).

**Evidence**

- `decision-register/gate-closure-implementation/services/REPORT.md`
- `decision-register/gate-closure-implementation/services/RESULTS.json`
- `decision-register/gate-closure-implementation/services/VALIDATION.json`
- `decision-register/launch-preparation-workstreams/operations/REPORT.md`
- `decision-register/launch-preparation-workstreams/operations/RESULTS.json`
- `decision-register/launch-preparation-workstreams/operations/evidence/ENGINE_OPERATIONS.json`
- `decision-register/launch-preparation-workstreams/release/EVIDENCE_DIGESTS.json`
- `decision-register/launch-preparation-workstreams/release/REPORT.md`
- `decision-register/launch-preparation-workstreams/release/RESULTS.json`
- `decision-register/launch-preparation-workstreams/runbook/REPORT.md`
- `decision-register/launch-preparation-workstreams/runbook/RESULTS.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Run the backup and the off-host restore on the production hosts (phase 2).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Create documented production snapshot and backup procedures. Verify consistent application/consensus/signer backups, retention, protected off-host storage and successful restoration against approved recovery objectives.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L05: Host identities, configuration digests, restricted services, backup/restore proof and alert delivery acknowledgement.

**Acceptance authority:** Storage/SRE leads, custodians and founder recovery review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Backup frequency, retention, destination and the restore path are approved and built, proven in CI. Off-host restore on the production hosts and acceptance under the acceptance profile remain open.

**Decision and record dependencies:** D10-Q01, D10-Q02, D10-Q03, D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 953–1025](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

<a id="g30"></a>
## G30 — Disaster recovery

**Status: PARTIAL**

**Requirement:** Recover from the required server, state, disk, network and resource failures using documented procedures. Preserve finalized history, supply and exclusive signing; meet approved service and recovery objectives.

**Completed work**

- Five local four-validator drills cover graceful restart, abrupt process loss, stopped restore and same-version replacement/restoration.
- All 261 checks passed and block commitment resumed. Runbook preparation defines halt and recovery conditions.
- Runbooks exist for every incident class (node/docs/operations/), and the CI staging network drills host loss, process kill, partition, peer drop, latency and loss (faults.py), the restore and the validator recovery; host loss on the real staging sentry passed once on 17 November 2026: off for 210 s, a block 33 s after power-on, against the 600 s target (P01_T05_HOST_LOSS_REAL_2026-11-10).

**Evidence**

- `decision-register/gate-closure-implementation/services/REPORT.md`
- `decision-register/gate-closure-implementation/services/RESULTS.json`
- `decision-register/gate-closure-implementation/services/VALIDATION.json`
- `decision-register/launch-preparation-workstreams/operations/REPORT.md`
- `decision-register/launch-preparation-workstreams/operations/RESULTS.json`
- `decision-register/launch-preparation-workstreams/operations/evidence/ENGINE_OPERATIONS.json`
- `decision-register/launch-preparation-workstreams/runbook/REPORT.md`
- `decision-register/launch-preparation-workstreams/runbook/RESULTS.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Run the campaign's fault part on the production hosts: about 30 of each quick fault and 3 to 5 of each heavy fault (campaign.py plans the batches).
- Reconcile state, supply, stake and signing safety after each (T6).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Recover from the required server, state, disk, network and resource failures using documented procedures. Preserve finalized history, supply and exclusive signing; meet approved service and recovery objectives.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L06: Signer exclusivity, backup epoch, anti-double-sign state, state compatibility and reviewed source/target upgrade pair.

**Acceptance authority:** SRE/incident lead and founder recovery review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The failure matrix is built and drilled in CI; the staging campaign's repetitions and timed distributions on the production hosts and acceptance under the acceptance profile remain open.

**Decision and record dependencies:** D06-Q01, D06-Q02, D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D10-Q01, D10-Q02, D10-Q03, D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 953–1025](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1431–1513](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

<a id="g31"></a>
## G31 — Security

**Status: PARTIAL**

**Requirement:** Complete the security review, under acceptance_profile (public review, AI review, founder sign-off; no independent audit), of the frozen protocol, cryptography, economic controls, interfaces, keys, dependencies, build/distribution chain and server configuration. Resolve every P0 and absolute launch blocker.

**Completed work**

- Security preparation defines 14 open review questions across nine areas, with 28 source/evidence hashes and 18 result/log hashes. Fifteen validator tests passed.
- Source reviews and malformed-input, replay, authority and atomicity checks exist across implementation packages.
- Maintained root integration and narrowed engine build add evidence while retaining explicit G35 and storage limitations.
- Completed internal source reviews of the durable root file adapter, actual Rust genesis consumer/helper, and selected Go provider files. Exact source pins match. The review handoff records unresolved production boundaries and the current Rust P-256 artifact evidence.
- Recorded Rick Glenn, CTO at Dytallix, as the supplied nominee for release coordination, validator operations, custody and review. His affiliation does not establish independent security review.
- Inspected the exact Linux ELF and the resolved providers in both immutable build and service images. Hashed libraries contain defined RSA, ECDSA, ECDH and TLS implementation symbols. This confirms provider presence without claiming application invocation.
- Internal reviews corrected two Cargo feature guard gaps and runtime cleanup defects. Final source/runtime reviews, full negative compiler checks and hashed component inventories are retained.
- Internal review checked feature separation, legacy compatibility, codec tests and root evidence validation. Bounded-read and stale-status issues were corrected; 23 root record-validator tests passed. Independent security acceptance was not granted.
- Completed internal provider classification for three exact static Linux Go executables and internal review of the development root intent component and service evidence. Recorded unavailable emulator mapping and finite inspection limits. No independent security signoff was issued.
- Completed bounded internal source/evidence review of helper changes and actual root persistence boundaries. Verified host isolation and cleanup for native CLI startup; preserved full OS/provider and independent acceptance limits.
- Added local correctness review and bounded emergency authority tests. Recorded separate operational halt preparation and unresolved production authority and qualification requirements. Internal agent review is not independent acceptance.
- Preserved pinned build and approval evidence, verified the exact two-amendment approval chain with 24 tests, and prepared bounded shared-host preservation and isolation controls. Internal review does not supply independent acceptance.
- Completed an internal review of 13 maintained source files. Resolved anchor-test isolation, same-block priority and receipt-query context. No blocking implementation finding remains within this scope.
- Candidate 15 deadline evidence isolated timing variance and an EACCES result for external SIGSTOP. The policy does not grant unconfined STOP to the helper. This was an internal development probe, not security acceptance.
- No independent audit or reviewer is available: AI review layers, a 30-day public review with a DGT bounty and the founder's checklist sign-off replace it, and G31 is accepted under that term (launch/approvals/P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13.json, decisions 1 and 3).
- The pre-freeze review package exists: launch/review/REVIEW_GUIDE.md and the first AI review, launch/review/AI_REVIEW_2026-11-28.md, marked a self-review (commits 992ec61 and 5534eb4).
- That review covered signing safety, the state gaps, alert delivery and the T4, T5 and T9 tools; of its eight findings, the two medium ones (no alert when the validator loses its sentry; two attack families with no staging runner) are open (launch/review/AI_REVIEW_2026-11-28.md).

**Evidence**

- `decision-register/gate-closure-implementation/pqc/CANDIDATE.json`
- `decision-register/gate-closure-implementation/pqc/REPORT.md`
- `decision-register/gate-closure-implementation/pqc/TEST_RESULTS.json`
- `decision-register/gate-closure-implementation/root/REPORT.md`
- `decision-register/gate-closure-implementation/root/RESULTS.json`
- `decision-register/launch-preparation-workstreams/security/REPORT.md`
- `decision-register/launch-preparation-workstreams/security/RESULTS.json`
- `decision-register/parallel-tracks-20260912/track-2/EVIDENCE_MANIFEST.json`
- `decision-register/parallel-tracks-20260912/track-2/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-2/TEST_RESULTS.json`
- `decision-register/production-integration/root/INTERNAL_REVIEW.md`
- `decision-register/production-integration/root/INTERNAL_RUST_REVIEW.json`
- `decision-register/production-integration/pqc/PROVIDER_SOURCE_REVIEW.json`
- `decision-register/production-integration/evidence/CURRENT_RUST_ARTIFACT_SCREEN.json`
- `decision-register/production-integration/REVIEW_HANDOFF.md`
- `decision-register/production-integration/records/ROLE_NOMINATIONS.json`
- `decision-register/production-integration/linux/retry/evidence/LINUX_APPLICATION_INVENTORY.json`
- `decision-register/production-integration/linux/retry/evidence/LINUX_LINKED_PROVIDERS.json`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/review/RUST_PROFILE_REVIEW.md`
- `decision-register/production-boundary-qualification/review/SDK_SUPERVISOR_REVIEW.md`
- `decision-register/production-boundary-qualification/review/LINUX_RUNNER_REVIEW.md`
- `decision-register/production-profile-finalization/REPORT.md`
- `decision-register/production-profile-finalization/RESULTS.json`
- `decision-register/production-profile-finalization/EVIDENCE_DIGESTS.json`
- `decision-register/production-profile-finalization/evidence/SOURCE_CHECK.json`
- `decision-register/production-profile-finalization/review/INTERNAL_CORRECTNESS_REVIEW.json`
- `decision-register/production-profile-finalization/review/REVIEW_RESOLUTIONS.json`
- `decision-register/production-profile-finalization/records/RESULTS.json`
- `decision-register/production-profile-finalization/records/ROOT_AUTHORITY_CONTRACT.md`
- `decision-register/linux-release-authority-qualification/REPORT.md`
- `decision-register/linux-release-authority-qualification/RESULTS.json`
- `decision-register/linux-release-authority-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/linux-release-authority-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/linux-release-authority-qualification/providers/REPORT.md`
- `decision-register/linux-release-authority-qualification/review/DEVELOPMENT_INTENT_INTERNAL_REVIEW.json`
- `decision-register/linux-release-authority-qualification/services/REPORT.md`
- `decision-register/linux-release-authority-qualification/review/SYSTEMD_HARNESS_INTERNAL_REVIEW.json`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/review/ROOT_HELPER_REVIEW.json`
- `decision-register/native-staging-production-closure/root/BOUNDARY_REVIEW.json`
- `decision-register/native-staging-production-closure/behavior/REPORT.md`
- `decision-register/native-staging-production-closure/staging/REPORT.md`
- `decision-register/emergency-transaction-freeze/REPORT.md`
- `decision-register/emergency-transaction-freeze/RESULTS.json`
- `decision-register/emergency-transaction-freeze/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-transaction-freeze/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-transaction-freeze/review/REVIEW.md`
- `decision-register/emergency-transaction-freeze/policy/POLICY_CONTRACT.md`
- `decision-register/emergency-transaction-freeze/integration/REPORT.md`
- `decision-register/emergency-release-staging/REPORT.md`
- `decision-register/emergency-release-staging/RESULTS.json`
- `decision-register/emergency-release-staging/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-release-staging/policy/VALIDATOR_IMPLEMENTATION.json`
- `decision-register/emergency-release-staging/linux/REPORT.md`
- `decision-register/emergency-release-staging/staging/REPORT.md`
- `decision-register/emergency-release-staging/native/REPORT.md`
- `decision-register/emergency-release-staging/native/RESULTS.json`
- `decision-register/emergency-release-staging/review/NATIVE_TOOL_REVIEW.md`
- `decision-register/emergency-release-staging/review/VALIDATION.json`
- `decision-register/emergency-upgrade-execution/REPORT.md`
- `decision-register/emergency-upgrade-execution/RESULTS.json`
- `decision-register/emergency-upgrade-execution/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-upgrade-execution/review/VALIDATION.json`
- `decision-register/emergency-upgrade-execution/review/REVIEW.md`
- `decision-register/cross-binary-release/native-launch-owner/execution-policy/production-owner-integration-v1/helper-candidate15-deadline-timing-diagnostic-v1/DIAGNOSTIC_RECORD.json`
- `decision-register/cross-binary-release/native-launch-owner/execution-policy/production-owner-integration-v1/helper-candidate15-supervisor-deadline-stall-native-v1/FAILURE_RECORD.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- AI-review the areas the first review did not cover: the engine fork, PQC libraries and G35 boundary, economics, governance execution, SDK and CLI, release build and genesis (launch/review/AI_REVIEW_2026-11-28.md).
- Decide findings 1 and 2 (launch/proposals/T06_SENTRY_WATCH_2026-11-28.md for finding 1).
- Freeze the candidate, fill the guide's open items (commit, digests, dates, bounty terms, labels), run the 30-day public review and fix or answer every finding (launch/review/REVIEW_GUIDE.md).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Complete the security review, under acceptance_profile (public review, AI review, founder sign-off; no independent audit), of the frozen protocol, cryptography, economic controls, interfaces, keys, dependencies, build/distribution chain and server configuration. Resolve every P0 and absolute launch blocker.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L03: Review scope, frozen candidate hashes, findings, remediation checks and signed acceptance.

**Acceptance authority:** Founder (accountable release authority); no independent audit: public and AI reviews under acceptance_profile. The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The review plan is decided and the pre-freeze guide and first AI self-review exist. The candidate is not frozen; AI reviews of the uncovered areas, findings 1 and 2, the 30-day public review and the founder's sign-off remain open.

**Decision and record dependencies:** D07-Q01, D10-Q01, D10-Q02, D10-Q03, D11-Q01, D11-Q02, D11-Q03, D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 1211–1295](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1857–1909](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source is pinned in decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json. New Rust implementation has local executable evidence. Prior Linux/native artifacts precede these changes. Production and G35 acceptance remain open.

<a id="g32"></a>
## G32 — Documentation

**Status: PARTIAL**

**Requirement:** Complete and freeze the required specifications, build/deployment instructions, operational and recovery runbooks, test reports and release evidence. Verify, on clean CI runners and by the founder on a clean machine, that they can be used without undocumented knowledge.

**Completed work**

- Protocol, economics, genesis and infrastructure drafts retain approval and gap records.
- Fifteen-step runbook maps all 35 gates and eight production records; fifteen structural tests pass.
- Maintained service and repeatable wallet-build instructions add executable local procedures.
- Added source-bound implementation reports, explicit input-binding limits, a review handoff and the supplied role nominations. Preserved earlier reports and their hashes. Current consumer reconciliation distinguishes the implemented development root path from unsupported production adapters.
- The maintained Linux build guide now records the actual build, reduced-profile failure, 36-check service result, cleanup and remaining architecture/provider limits. Earlier failed build and harness records remain unchanged.
- Maintained profile/service/client procedures, source checks and the CI signature-policy target were updated. A seven-question production input packet uses the existing canonical IDs.
- Updated maintained Linux build and service documentation for the selected component set, bounded systemd test setup and verified-helper scratch execution requirement. Prepared field-level evidence for 112 populated production inputs while preserving unset production values.
- Added helper execution documentation and source-bound root/validator implementation contracts. Reconciled all34 existing questions with required work and acceptance evidence in one supplemental decision packet.
- Documented the development emergency control contract and prepared a separate full-consensus-halt procedure. Corrected the stale engineering percentage explanation; no measured replacement score is claimed.
- Documented emergency service configuration, real upgrade executor requirements and current production-input dependencies. Corrected stale maintained root documentation and linked explicit user approvals.
- Updated maintained emergency and upgrade specifications, source snapshots, current work queue and public custody intake. Recorded test scope and explicit cross-binary version-preservation limits.
- The readable gate list is generated from LAUNCH_GATES.json by gate_master.py and checked by its test, and superseded records carry dated historical banners (launch/approvals/P01_E05_LAUNCH_RECORDS_2026-10-10.json; node/tools/mainnet-preparation/test_gate_master.py).
- Runbooks cover halt, fork, restart, upgrade failure, validator recovery, disaster recovery, key compromise, supply mismatch, resource exhaustion and monitoring (node/docs/operations/), and the reproducible release is documented (release/README.md).
- Clean-environment proof is the CI host-install and staging-network jobs plus the founder's recorded walkthrough; no second interpretation is required (launch/approvals/P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13.json, decision 7).

**Evidence**

- `decision-register/gate-closure-implementation/services/REPORT.md`
- `decision-register/gate-closure-implementation/services/RESULTS.json`
- `decision-register/gate-closure-implementation/services/VALIDATION.json`
- `decision-register/gate-closure-implementation/wallet/REPORT.md`
- `decision-register/gate-closure-implementation/wallet/RESULTS.json`
- `decision-register/launch-preparation-workstreams/genesis/REPORT.md`
- `decision-register/launch-preparation-workstreams/genesis/RESULTS.json`
- `decision-register/launch-preparation-workstreams/release/EVIDENCE_DIGESTS.json`
- `decision-register/launch-preparation-workstreams/release/REPORT.md`
- `decision-register/launch-preparation-workstreams/release/RESULTS.json`
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json`
- `decision-register/launch-preparation-workstreams/runbook/REPORT.md`
- `decision-register/launch-preparation-workstreams/runbook/RESULTS.json`
- `decision-register/parallel-tracks-20260912/track-4/EVIDENCE_MANIFEST.json`
- `decision-register/parallel-tracks-20260912/track-4/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-4/TEST_RESULTS.json`
- `decision-register/production-integration/REVIEW_HANDOFF.md`
- `decision-register/production-integration/records/REPORT.md`
- `decision-register/production-integration/records/ROLE_NOMINATIONS.md`
- `decision-register/production-integration/records/bindings/CONSUMER_RECONCILIATION/ASSESSMENT.md`
- `decision-register/production-integration/linux/retry/REPORT.md`
- `decision-register/production-integration/linux/retry/SERVICE_SOURCE_AFTER.json`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/rust/RESULTS.json`
- `decision-register/production-boundary-qualification/integration/REPORT.md`
- `decision-register/production-boundary-qualification/records/DECISION_QUEUE.md`
- `decision-register/linux-release-authority-qualification/REPORT.md`
- `decision-register/linux-release-authority-qualification/RESULTS.json`
- `decision-register/linux-release-authority-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/linux-release-authority-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/linux-release-authority-qualification/documentation/CHANGES.json`
- `decision-register/linux-release-authority-qualification/records/REPORT.md`
- `decision-register/linux-release-authority-qualification/services/REPORT.md`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/root-helper/REPORT.md`
- `decision-register/native-staging-production-closure/root/INTEGRATION_CONTRACT.md`
- `decision-register/native-staging-production-closure/decisions/REPORT.md`
- `decision-register/emergency-transaction-freeze/REPORT.md`
- `decision-register/emergency-transaction-freeze/RESULTS.json`
- `decision-register/emergency-transaction-freeze/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-transaction-freeze/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-transaction-freeze/evidence/parent-sources/emergency-transaction-freeze.md`
- `decision-register/emergency-transaction-freeze/evidence/parent-sources/full-consensus-halt-procedure.draft.md`
- `decision-register/emergency-transaction-freeze/policy/PROGRESS_ASSESSMENT.md`
- `decision-register/emergency-release-staging/REPORT.md`
- `decision-register/emergency-release-staging/RESULTS.json`
- `decision-register/emergency-release-staging/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-release-staging/service/REPORT.md`
- `decision-register/emergency-release-staging/upgrade/DOCUMENT_CHANGES.json`
- `decision-register/emergency-release-staging/records/REPORT.md`
- `decision-register/emergency-release-staging/policy/CURRENT_APPROVAL_STATUS.md`
- `decision-register/emergency-upgrade-execution/REPORT.md`
- `decision-register/emergency-upgrade-execution/RESULTS.json`
- `decision-register/emergency-upgrade-execution/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-upgrade-execution/custody/INTAKE.md`
- `decision-register/emergency-upgrade-execution/review/REVIEW.md`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Bring the remaining gate records and triage labels up to the code (launch/review/AI_REVIEW_2026-11-28.md, finding 4).
- Update the documents to the frozen candidate and fill the final values, commands and roles; the founder holds every role (launch/approvals/P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13.json, decision 6).
- Record the founder's walkthrough of the final runbooks on a clean machine (decision 7).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Complete and freeze the required specifications, build/deployment instructions, operational and recovery runbooks, test reports and release evidence. Verify, on clean CI runners and by the founder on a clean machine, that they can be used without undocumented knowledge.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L09: Seven complete reviewed frozen-candidate simulation records under the existing execution plan.

**Acceptance authority:** Documentation/release leads, founder walkthrough and CI clean-environment runs. The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The generated gate list, runbooks, release guide and review guide exist. The AI review found 29 gates and four triage labels behind the code (finding 4); final values, documents for the frozen candidate and the founder's walkthrough remain open.

**Decision and record dependencies:** D07-Q01, D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 681–711](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 757–801](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 1297–1347](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 2063–2113](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source is pinned in decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json. New Rust implementation has local executable evidence. Prior Linux/native artifacts precede these changes. Production and G35 acceptance remain open.

<a id="g33"></a>
## G33 — Developer onboarding

**Status: PARTIAL**

**Requirement:** Provide functional developer onboarding for the frozen network, SDK, CLI and documented interfaces. Verify clean setup, account/key handling, signing, submission, receipts, failures and network selection.

**Completed work**

- Portable SDK source archive contains 106 files and passed 171 runtime plus 21 documentation tests without a sibling node checkout.
- Actual-engine native/browser client compatibility is recorded.
- Maintained wallet regression suite and reproducible generated assets now have local build evidence.
- A separate local ordinary CLI profile reuses unchanged command code and preserves default CLI behavior and Cargo.lock. Selected/default tests, packaging checks and exact native artifact/source identities passed.
- Implemented the explicit strict-local-mldsa65 SDK profile and graph guard while retaining default compatibility. Produced and verified standalone source and Linux binary bundles. Used the extracted Linux CLI through actual installed services.
- Executed the exact clean-extracted strict Linux CLI natively on Ubuntu/glibc2.39. Help/version and24 outer checks passed under temporary nonroot isolated units, with binary/library hashes and cleanup checked. This proves bounded startup compatibility only.
- The retained Linux SDK client completed ordinary submission and receipt checks against the actual native engine RPC endpoint, including successful execution after emergency resume.
- Added and locally checked the process-interface route for emergency receipt queries. Exact digest parsing and consensus query context now have evidence.
- The SDK and CLI reach nodes over the post-quantum client channel with no TLS, and a local gateway serves browsers (E04 gap 19, closed; node/docs/architecture/client-channel-v1.md); keys use the encrypted keystore v2 (E04 gap 16; node/docs/architecture/keystore-v2.md).
- The CLI wallet is the launch wallet, released as a Linux x86_64 binary and installable from source with cargo install --locked; the graphical wallet is POST MAINNET (launch/approvals/P01_E06_RELEASE_2026-10-05.json; D07-Q01 in launch/MAINNET_DECISION_REGISTER.json; release/README.md).
- CI's load, governance and recovery campaigns create wallets and sign and submit through the release CLI (node/docs/mainnet/launch-rehearsals.md, T3 and T4).

**Evidence**

- `decision-register/engine-wallet-qualification/ACCEPTANCE.json`
- `decision-register/engine-wallet-qualification/APPROVAL.json`
- `decision-register/engine-wallet-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/engine-wallet-qualification/REPORT.md`
- `decision-register/engine-wallet-qualification/TEST_RESULTS.json`
- `decision-register/engine-wallet-qualification/VALIDATION.json`
- `decision-register/gate-closure-implementation/wallet/REPORT.md`
- `decision-register/gate-closure-implementation/wallet/RESULTS.json`
- `decision-register/launch-preparation-workstreams/runbook/REPORT.md`
- `decision-register/launch-preparation-workstreams/runbook/RESULTS.json`
- `decision-register/ordinary-client-compatibility/ACCEPTANCE.json`
- `decision-register/ordinary-client-compatibility/APPROVAL.json`
- `decision-register/ordinary-client-compatibility/REPORT.md`
- `decision-register/ordinary-client-compatibility/TEST_RESULTS.json`
- `decision-register/ordinary-client-compatibility/VALIDATION.json`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/sdk/RESULTS.json`
- `decision-register/production-boundary-qualification/sdk/REPORT.md`
- `decision-register/linux-release-authority-qualification/REPORT.md`
- `decision-register/linux-release-authority-qualification/RESULTS.json`
- `decision-register/linux-release-authority-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/linux-release-authority-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/linux-release-authority-qualification/sdk/REPORT.md`
- `decision-register/linux-release-authority-qualification/sdk/LINUX_BUNDLE_REPORT.md`
- `decision-register/linux-release-authority-qualification/sdk/LINUX_BUNDLE_USE_QUALIFICATION.json`
- `decision-register/linux-release-authority-qualification/services/REPORT.md`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/staging/REPORT.md`
- `decision-register/native-staging-production-closure/staging/RESULTS.json`
- `decision-register/emergency-release-staging/REPORT.md`
- `decision-register/emergency-release-staging/RESULTS.json`
- `decision-register/emergency-release-staging/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-release-staging/native/REPORT.md`
- `decision-register/emergency-release-staging/native/RESULTS.json`
- `decision-register/emergency-release-staging/review/NATIVE_TOOL_REVIEW.md`
- `decision-register/emergency-release-staging/review/VALIDATION.json`
- `decision-register/emergency-upgrade-execution/REPORT.md`
- `decision-register/emergency-upgrade-execution/RESULTS.json`
- `decision-register/emergency-upgrade-execution/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-upgrade-execution/integration/RESULTS.json`
- `decision-register/emergency-upgrade-execution/consensus/REPORT.md`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Publish the CLI and SDK from the frozen release with matching digests (release/README.md).
- Record the founder's walkthrough of the developer instructions on a clean machine (launch/approvals/P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13.json, decision 7).
- Check endpoint pinning, receipts and documented failure paths on the final candidate, as the requirement asks.
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Provide functional developer onboarding for the frozen network, SDK, CLI and documented interfaces. Verify clean setup, account/key handling, signing, submission, receipts, failures and network selection.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L07: Frozen hosted wallet and independent RPC evidence, receipt verification and complete supply reconciliation.

**Acceptance authority:** SDK lead and founder developer review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The SDK and CLI run over the post-quantum client channel, the CLI is the launch wallet and CI drives it end to end. The release is not frozen; the founder's clean-machine walkthrough of the developer instructions and acceptance remain open.

**Decision and record dependencies:** D07-Q01, D10-Q01, D10-Q02, D10-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 273–341](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 803–857](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 2115–2155](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source is pinned in decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json. New Rust implementation has local executable evidence. Prior Linux/native artifacts precede these changes. Production and G35 acceptance remain open.

<a id="g34"></a>
## G34 — Validator onboarding

**Status: PARTIAL**

**Requirement:** Onboard verified validator operators with accepted roles, custody, funded stake, key proofs and infrastructure. Demonstrate clean deployment, admission, synchronization, participation, rotation, exit and recovery using approved procedures.

**Completed work**

- Permissioned registration, new-key proof, H+2 activation and rotation passed local lifecycle checks.
- Operator and infrastructure record packets identify missing production fields.
- Maintained service supervision and runbook sequence provide local preparation evidence.
- Recorded the supplied validator-operator nomination for Rick Glenn, CTO at Dytallix. Typed input checks now validate supplied public validator/peer mappings and funded delegations. Read-only discovery reconfirmed three Hetzner hosts and 21 foundation hashes; it found no accepted operator records.
- The existing role nominations now have explicit appointment/independence input fields in the seven-question packet. Linux tests demonstrate nonroot process operation, not accepted human operator appointments.
- Prepared concrete role, control-group, root custody and topology proposals under the existing question IDs. The review validator checks required public evidence and declared separation but cannot appoint operators or accept records.
- Prepared evidence-bound production input records and verified local installed service behavior. Preserved all missing production fields and human approvals. No operator appointment, custody acceptance or production onboarding was fabricated.
- Refreshed Hetzner asset evidence and production decision dependencies while preserving operator nominations and missing appointments. Shared asset availability does not establish approved validator placement or independent controllers.
- Launch runs one validator, the founder's, on two seats: a private validator and a public sentry on the founder's two 4 GB servers; more validators join later by on-chain registration (launch/approvals/P01_E05_SOLO_LAUNCH_2026-10-03.json; P01_E05_TWO_SEATS_2026-10-11.json).
- Validator set values are approved: 16 active (bounds 4 to 32) and a 100,000 DGT minimum self-bond (D09-Q01, launch/approvals/P01_E05_VALUES_2_2026-09-30.json); the validator key tool is built (E04 gap 17, node/docs/architecture/key-tooling-v1.md).
- The rehearsal chain dytallix-staging-3 was installed on both production hosts on 11 November 2026 and the validator recovery drill passed there (launch/approvals/P01_T06_STAGING_3_INSTALL_2026-11-11.json; launch/operations/runs/2026-11-11-staging-3-t9.md).

**Evidence**

- `batch-8/implementation/APPROVAL.json`
- `batch-8/implementation/REPORT.md`
- `batch-8/implementation/TEST_RESULTS.json`
- `batch-8/implementation/VALIDATION.json`
- `decision-register/gate-closure-implementation/services/REPORT.md`
- `decision-register/gate-closure-implementation/services/RESULTS.json`
- `decision-register/gate-closure-implementation/services/VALIDATION.json`
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json`
- `decision-register/launch-preparation-workstreams/runbook/REPORT.md`
- `decision-register/launch-preparation-workstreams/runbook/RESULTS.json`
- `decision-register/parallel-tracks-20260912/track-4/EVIDENCE_MANIFEST.json`
- `decision-register/parallel-tracks-20260912/track-4/REPORT.md`
- `decision-register/parallel-tracks-20260912/track-4/TEST_RESULTS.json`
- `decision-register/production-integration/records/ROLE_NOMINATIONS.json`
- `decision-register/production-integration/records/bindings/RESULTS.json`
- `decision-register/production-integration/records/discovery/REPORT.md`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/records/RESULTS.json`
- `decision-register/production-boundary-qualification/records/DECISION_QUEUE.md`
- `decision-register/production-boundary-qualification/integration/RESULTS.json`
- `decision-register/production-profile-finalization/REPORT.md`
- `decision-register/production-profile-finalization/RESULTS.json`
- `decision-register/production-profile-finalization/EVIDENCE_DIGESTS.json`
- `decision-register/production-profile-finalization/evidence/SOURCE_CHECK.json`
- `decision-register/production-profile-finalization/records/DECISION_QUEUE.md`
- `decision-register/production-profile-finalization/records/ROOT_AUTHORITY_CONTRACT.md`
- `decision-register/production-profile-finalization/records/RESULTS.json`
- `decision-register/linux-release-authority-qualification/REPORT.md`
- `decision-register/linux-release-authority-qualification/RESULTS.json`
- `decision-register/linux-release-authority-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/linux-release-authority-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/linux-release-authority-qualification/records/REPORT.md`
- `decision-register/linux-release-authority-qualification/services/REPORT.md`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/staging/REPORT.md`
- `decision-register/native-staging-production-closure/decisions/REPORT.md`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Record D09-Q02 and the validator self-bond amount (launch/MAINNET_DECISION_REGISTER.json; launch/GENESIS_FRAMEWORK.md section 7).
- Close D12-Q03, open in the register and launch/GENESIS_FRAMEWORK.md section 7 although launch/approvals/P01_E05_HOSTING_2026-10-11.json accepted Hetzner.
- Wipe and re-provision the hosts for genesis after the staging runs (launch/approvals/P01_E05_SOLO_LAUNCH_2026-10-03.json).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** Onboard verified validator operators with accepted roles, custody, funded stake, key proofs and infrastructure. Demonstrate clean deployment, admission, synchronization, participation, rotation, exit and recovery using approved procedures.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L01: Verified preparable fields; approved input policy and role assignments. Final candidate, production-key and genesis bindings remain pending until L11-L13.
- L05: Host identities, configuration digests, restricted services, backup/restore proof and alert delivery acknowledgement.
- L12: Authenticated approved distribution, signer/revocation checks and per-host exact artifact/config/genesis equality.

**Acceptance authority:** Validator/SRE leads, operators and founder onboarding review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** The one-validator launch on two hosts, the validator set values and key tooling are approved and built, and staging runs on the production hosts. D09-Q02 (initial operators and custody), the self-bond amount and D12-Q03 remain open.

**Decision and record dependencies:** D09-Q01, D09-Q02, D09-Q03, D09-Q04, D09-Q05, D10-Q01, D10-Q02, D10-Q03, D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- [USER_LAUNCH_REQUIREMENTS.txt lines 343–417](USER_LAUNCH_REQUIREMENTS.txt)
- [USER_LAUNCH_REQUIREMENTS.txt lines 757–801](USER_LAUNCH_REQUIREMENTS.txt)
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Current source boundary:** Current source and saved evidence are checked in decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json. The root-helper change has native local tests; the prior Linux application predates it. Native Hetzner qualification in this queue covers strict CLI startup only. No full native validator staging or production acceptance is claimed.

<a id="g35"></a>
## G35 — No quantum-vulnerable asymmetric cryptography inside the production trust boundary

**Status: PARTIAL**

**Requirement:** No quantum-vulnerable asymmetric cryptography may establish or protect trust inside the production trust boundary.

**Completed work**

- Approved profile fixes operational ML-DSA-65, peer ML-KEM-768 and separate SLH-DSA root roles.
- Selected engine build excludes Comet classical key types, SecretConnection, libp2p/Noise and remote signer paths. Later cleanup removed inactive gRPC, SQL, profiling, Prometheus HTTP listener and explicit RPC TLS paths.
- Earlier HTTP/TLS engine inventories record 20 prohibited packages/1,977 symbol matches on macOS and 19 packages/1,919 matches on Linux. These are historical inventory matches, not unique algorithm counts or the new IPC artifact result.
- Actual-engine compatibility, maintained root validation and same-host engine/WASM reproduction provide bounded evidence.
- The explicit combined-tag Go IPC engine excludes net/http, crypto/tls, classical asymmetric packages, WebSocket/CORS, Viper/Afero and Prometheus from its selected graph. macOS and Linux ARM64 artifacts each have zero detected prohibited package/symbol matches and byte-identical same-host rebuilds.
- Internal review found only disabled stubs, ABI declarations and return-only markers in the two selected Go provider packages. Existing checker FAIL/NOT_GRANTED results are preserved pending acceptance.
- The new Hyper path passed 160 checks through four actual engines. The development root genesis path passed separate atomic-state and actual application-CLI checks. Neither result grants production acceptance.
- Inspection of the newly built Rust application still confirms three ring P-256 text symbols and a Security.framework link. This is a current compiled-artifact blocker, not only a source dependency concern.
- The exact Linux ARM64 application requires libssl.so.3 and libcrypto.so.3. The linked-provider record hashes both image-specific library sets and confirms exported RSA, ECDSA, ECDH and TLS implementations. Zero targeted matches in the application symbol table do not remove this provider blocker.
- The reduced pqc-fips204-only application profile fails to compile because RPC code imports a disabled oracle module. The explicit default feature set builds and passes local service checks; it is not an approved production exclusion profile.
- Selected application, bridge and ordinary CLI builds remove the identified classical dependency paths. Exact native screens and x86_64 app/adapter library closure inspection found no targeted classical matches or OpenSSL links. Root-enabled native and Linux integration passed with builtin supervisor hashes.
- Removed recorded legacy PQC and development-87 implementations from the selected native application. The exact executable has zero matches for the recorded classical, pre-standard PQC, unselected ML-DSA and prohibited-provider patterns. ML-DSA-65 and both storage codec markers are present. Selected dependency graphs contain 114 native/113 Linux packages and only ML-DSA-65 FIPS 204 features. Native combined 182 consensus/client plus 6 transport checks passed; no new Linux execution or production acceptance occurred.
- Inspected the new selected Linux application, adapter and strict SDK artifacts. Recorded zero matches under the named prohibited-implementation rules. Classified disabled Go BoringCrypto stubs, no-op markers and generated metadata separately. Exercised exact selected artifacts under local systemd. Full provider closure remains incomplete, including an unavailable emulator mapping; no G35 acceptance is claimed.
- Executed the prior strict CLI natively with no network or chain state and verified four expected host library hashes. Full loaded-provider maps were not captured. Added and locally tested explicit root-helper scratch selection; production policy remains unset and the Linux app is not rebuilt. Required missing interfaces and root/validator behavior remain explicit.
- Added SLH-DSA emergency authorization and fail-closed helper handling to current development sources. Prior sealed Linux artifacts predate these changes and require rebuild and complete boundary qualification. G35 remains a mandatory launch veto.
- Rebuilt current application/helper Linux artifacts and completed finite dependency/symbol checks. Extended strict service configuration for the emergency verifier. No complete operating-system, provider, public-interface or custody acceptance is inferred. The pinned stack completed the native lifecycle fixture. Observed process/provider mappings remain bounded evidence with explicit collection gaps.
- Extended SLH-DSA emergency and upgrade consumers with exact signed bindings, replay checks and atomic migration. Production guards remain enabled. Current source and local evidence are pinned; no final binary acceptance is claimed.
- E01 source-level engineering is complete: Cargo.lock has no classical asymmetric crate, the Go engine, bridge and root verifier graphs have no prohibited package, and the fork's classical code is deleted (E04 gap 20) (node/docs/mainnet/e01-source-boundary.md).
- Classical TLS is gone from the client edges: the SDK and CLI use the post-quantum client channel (E04 gap 19, node/docs/mainnet/e04-requirement-triage.md), and alerts leave each host only through curl, so no release binary carries TLS (launch/review/AI_REVIEW_2026-11-28.md).
- CI enforces the E01 inventory (node/scripts/e01_inventory.py --check, run by .github/workflows/mainnet.yml); the founder accepts G35 evidence with those checks and the veto stays (launch/approvals/P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13.json, decision 3).

**Evidence**

- `decision-register/gate-closure-implementation/engine-runtime/EVIDENCE_DIGESTS.json`
- `decision-register/gate-closure-implementation/engine-runtime/REPORT.md`
- `decision-register/gate-closure-implementation/engine-runtime/RESULTS.json`
- `decision-register/gate-closure-implementation/engine-runtime/evidence/ENGINE_RUNTIME.json`
- `decision-register/gate-closure-implementation/pqc/CANDIDATE.json`
- `decision-register/gate-closure-implementation/pqc/REPORT.md`
- `decision-register/gate-closure-implementation/pqc/TEST_RESULTS.json`
- `decision-register/gate-closure-implementation/root/REPORT.md`
- `decision-register/gate-closure-implementation/root/RESULTS.json`
- `decision-register/gate-closure-implementation/wallet/REPORT.md`
- `decision-register/gate-closure-implementation/wallet/RESULTS.json`
- `decision-register/launch-preparation-workstreams/security/REPORT.md`
- `decision-register/launch-preparation-workstreams/security/RESULTS.json`
- `decision-register/pqc-build-boundary/ACCEPTANCE.json`
- `decision-register/pqc-build-boundary/EVIDENCE_DIGESTS.json`
- `decision-register/pqc-build-boundary/REPORT.md`
- `decision-register/pqc-build-boundary/TEST_RESULTS.json`
- `decision-register/pqc-build-boundary/VALIDATION.json`
- `decision-register/pqc-only-launch-gate/APPROVAL.json`
- `decision-register/pqc-only-launch-gate/REPORT.md`
- `decision-register/pqc-only-launch-gate/VALIDATION.json`
- `decision-register/pqc-profile/ACCEPTANCE.json`
- `decision-register/pqc-profile/APPROVAL.json`
- `decision-register/pqc-profile/REPORT.md`
- `decision-register/pqc-profile/TEST_RESULTS.json`
- `decision-register/pqc-profile/VALIDATION.json`
- `decision-register/pqc-transport-integration/ACCEPTANCE.json`
- `decision-register/pqc-transport-integration/EVIDENCE_DIGESTS.json`
- `decision-register/pqc-transport-integration/REPORT.md`
- `decision-register/pqc-transport-integration/TEST_RESULTS.json`
- `decision-register/pqc-transport-integration/VALIDATION.json`
- `decision-register/production-integration/pqc/QUALIFICATION.json`
- `decision-register/production-integration/pqc/PROVIDER_SOURCE_REVIEW.json`
- `decision-register/production-integration/pqc/http-adapter/RESULTS.json`
- `decision-register/production-integration/pqc/ipc-runtime/RESULTS.json`
- `decision-register/production-integration/root/RESULTS.json`
- `decision-register/production-integration/evidence/CURRENT_RUST_ARTIFACT_SCREEN.json`
- `decision-register/production-integration/evidence/FINAL_SOURCE_CHECK.json`
- `decision-register/production-integration/linux/retry/RESULTS.json`
- `decision-register/production-integration/linux/retry/evidence/LINUX_APPLICATION_INVENTORY.json`
- `decision-register/production-integration/linux/retry/evidence/LINUX_LINKED_PROVIDERS.json`
- `decision-register/production-integration/linux/retry/attempt-minimal-feature/RUST_BUILD.json`
- `decision-register/production-boundary-qualification/REPORT.md`
- `decision-register/production-boundary-qualification/RESULTS.json`
- `decision-register/production-boundary-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/production-boundary-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/production-boundary-qualification/rust/RESULTS.json`
- `decision-register/production-boundary-qualification/sdk/RESULTS.json`
- `decision-register/production-boundary-qualification/linux-x86/REPORT.md`
- `decision-register/production-boundary-qualification/integration/RESULTS.json`
- `decision-register/production-boundary-qualification/review/RUST_PROFILE_REVIEW.md`
- `decision-register/production-profile-finalization/REPORT.md`
- `decision-register/production-profile-finalization/RESULTS.json`
- `decision-register/production-profile-finalization/EVIDENCE_DIGESTS.json`
- `decision-register/production-profile-finalization/evidence/SOURCE_CHECK.json`
- `decision-register/production-profile-finalization/crypto/RESULTS.json`
- `decision-register/production-profile-finalization/crypto/selected-graph.json`
- `decision-register/production-profile-finalization/crypto/selected-linux-graph.json`
- `decision-register/production-profile-finalization/evidence/ARTIFACT_INSPECTION.json`
- `decision-register/production-profile-finalization/evidence/PINNED_NATIVE_ARCHIVES.json`
- `decision-register/production-profile-finalization/integration/native01/RUNTIME.json`
- `decision-register/production-profile-finalization/records/DECISION_QUEUE.md`
- `decision-register/linux-release-authority-qualification/REPORT.md`
- `decision-register/linux-release-authority-qualification/RESULTS.json`
- `decision-register/linux-release-authority-qualification/EVIDENCE_DIGESTS.json`
- `decision-register/linux-release-authority-qualification/evidence/SOURCE_CHECK.json`
- `decision-register/linux-release-authority-qualification/linux/REPORT.md`
- `decision-register/linux-release-authority-qualification/sdk/REPORT.md`
- `decision-register/linux-release-authority-qualification/providers/REPORT.md`
- `decision-register/linux-release-authority-qualification/services/REPORT.md`
- `decision-register/linux-release-authority-qualification/root/REPORT.md`
- `decision-register/native-staging-production-closure/REPORT.md`
- `decision-register/native-staging-production-closure/RESULTS.json`
- `decision-register/native-staging-production-closure/EVIDENCE_DIGESTS.json`
- `decision-register/native-staging-production-closure/evidence/SOURCE_CHECK.json`
- `decision-register/native-staging-production-closure/staging/REPORT.md`
- `decision-register/native-staging-production-closure/root-helper/REPORT.md`
- `decision-register/native-staging-production-closure/behavior/REPORT.md`
- `decision-register/native-staging-production-closure/root/INTEGRATION_CONTRACT.md`
- `decision-register/native-staging-production-closure/decisions/REPORT.md`
- `decision-register/emergency-transaction-freeze/REPORT.md`
- `decision-register/emergency-transaction-freeze/RESULTS.json`
- `decision-register/emergency-transaction-freeze/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-transaction-freeze/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-transaction-freeze/verifier/REPORT.md`
- `decision-register/emergency-transaction-freeze/integration/REPORT.md`
- `decision-register/emergency-transaction-freeze/review/REVIEW.md`
- `decision-register/emergency-release-staging/REPORT.md`
- `decision-register/emergency-release-staging/RESULTS.json`
- `decision-register/emergency-release-staging/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-release-staging/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-release-staging/linux/REPORT.md`
- `decision-register/emergency-release-staging/linux/evidence/ARTIFACT_HANDOFF.json`
- `decision-register/emergency-release-staging/service/REPORT.md`
- `decision-register/emergency-release-staging/native/REPORT.md`
- `decision-register/emergency-release-staging/native/RESULTS.json`
- `decision-register/emergency-release-staging/review/NATIVE_TOOL_REVIEW.md`
- `decision-register/emergency-release-staging/review/VALIDATION.json`
- `decision-register/emergency-upgrade-execution/REPORT.md`
- `decision-register/emergency-upgrade-execution/RESULTS.json`
- `decision-register/emergency-upgrade-execution/EVIDENCE_DIGESTS.json`
- `decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json`
- `decision-register/emergency-upgrade-execution/emergency/REPORT.md`
- `decision-register/emergency-upgrade-execution/verifier/REPORT.md`
- `decision-register/emergency-upgrade-execution/upgrade/REPORT.md`
- `decision-register/emergency-upgrade-execution/review/VALIDATION.json`

Exact SHA-256 values are in this gate's JSON evidence entries. Package result records identify commands, source/artifact hashes, logs and execution limits.

**Remaining work**

- Classify the crypto/internal/boring markers and every loaded provider in the compiled production binaries (T01, node/docs/mainnet/e01-source-boundary.md).
- Freeze the release and qualify the live peer path on separate hosts (E06 and T02, node/docs/mainnet/e01-source-boundary.md).
- AI-review the PQC libraries and the G35 boundary, which the first AI review did not cover (launch/review/AI_REVIEW_2026-11-28.md).
- Record the founder's acceptance under acceptance_profile.

**Acceptance requirement:** No quantum-vulnerable asymmetric cryptography may establish or protect trust inside the production trust boundary.

- Use the exact frozen source, binary/image, genesis and configuration hashes. Record the environment, operators, start/end times, procedure, raw evidence digest, reviewer and unresolved defects.
- Satisfy all gate-specific requirements and approved thresholds. Resolve affected P0 defects and absolute launch blockers. Requalify affected evidence after candidate changes.
- Record the founder's acceptance under acceptance_profile; it is not independent (P01_E06_NO_INDEPENDENT_REVIEW_2026-11-13). Agent assessments and local test passes do not supply that acceptance.
- L02: Frozen source, locks, build environment, executables, configuration templates and provider inventories; the founder's G35 acceptance. Final production genesis bytes are bound at L11.
- L03: Review scope, frozen candidate hashes, findings, remediation checks and signed acceptance.
- L10: Explicit ceremony authorization, public key validation, custody roles and recovery procedures. Never export private material.
- L12: Authenticated approved distribution, signer/revocation checks and per-host exact artifact/config/genesis equality.

**Acceptance authority:** Founder protocol, cryptography, release and operator review (not independent). The founder accepts under the acceptance profile; there is no independent reviewer. The acceptance record remains unset.

**Current blocker:** Mandatory veto remains active. E01 source work is complete and CI checks the inventory. Compiled artifacts and loaded providers (T01), the live peer path (T02), the frozen release and the founder's acceptance remain open.

**Decision and record dependencies:** D06-Q01, D06-Q02, D10-Q01, D10-Q02, D10-Q03, D12-Q01, D12-Q02, D12-Q03, D14-Q01, D14-Q02, D14-Q03. See exact questions and source status in this gate's JSON record.

**Requirement sources**

- `decision-register/pqc-profile/GATE_SPEC.json /requirement`
- [MAINNET_EXECUTION_PLAN.md: Evidence and status rules; Stage gates; Seven simulation runs](MAINNET_EXECUTION_PLAN.md)
- `decision-register/launch-preparation-workstreams/runbook/CHECKLIST.json /steps`

**Exact G35 required evidence**

- Versioned algorithm/parameter profile by role and exact standards revisions including applicable errata
- Source/configuration/dependency crypto bill of materials plus reproducible release artifact hashes and loaded-library inspection
- Complete PQC peer identity, authenticated key establishment and record-layer integration, with no prohibited fallback
- Operational signing, account/key migration, consensus, SDK, wallet, receipts, restart, RPC and light-client tests against the exact candidate
- Separate root authorization with trusted keys, policy, replay persistence, custody, rotation and actual genesis/upgrade/emergency execution checks
- Interoperability, known-answer, malformed-input, downgrade-rejection, resource-limit and side-channel review evidence
- Founder protocol, cryptography, release and operator review (acceptance_profile; not independent) tied to the exact source and artifact hashes

**Original formal pass rule:** All required evidence must be complete, accepted under acceptance_profile and current for the production candidate. Any unknown, failed check or missing integration keeps G35 FAIL and mainnet NO_GO.
The archived FAIL term denotes failed formal qualification. The current progress term is PARTIAL. The launch veto remains active.

**Current source boundary:** Current source is pinned in decision-register/emergency-upgrade-execution/evidence/SOURCE_CHECK.json. New Rust implementation has local executable evidence. Prior Linux/native artifacts precede these changes. Production and G35 acceptance remain open.
