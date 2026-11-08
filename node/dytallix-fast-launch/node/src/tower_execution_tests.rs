//! Tower transactions in CheckTx, proposal building and block execution
//! (Towers plan 1, Task 4). Mounted under `consensus_settlement` so the tests
//! can reach `wire`, `prepare` and the history check.
//!
//! Two chain shapes run the same transactions: `Kind::Ordinary` executes them
//! through `combined_transaction` and the combined proposal builder with the
//! shared block meter; `Kind::Plain` has no ordinary profile and uses the
//! plain proposal builder and the plain execution path.
use super::ordinary_support;
use super::*;
use crate::crypto::{ActivePQC, PQC};
use crate::tower_execution::{
    admit, decode_tower, TowerTx, TOWER_BLOCK_HASH, TOWER_EPOCH_STALE, TOWER_FROZEN, TOWER_HEIGHT,
    TOWER_INACTIVE, TOWER_KEY, TOWER_KEY_EXPIRED, TOWER_NOT_A_CONFLICT, TOWER_ROTATION_EPOCH,
    TOWER_ROTATION_KEY_REUSED, TOWER_SIGNATURE, TOWER_VERSION,
};
use crate::tower_state::{
    certificate_key, checkpoint_key, rotation_key, span_key, stage, CommitteeKeyRecord, KeySpan,
    TowerConfig, TowerStatus, TowerView,
};
use dytallix_protocol_types::ordinary::Action;
use dytallix_protocol_types::tower::{
    key_id, CertificateConflict, CheckpointCertificate, CommitteeRotation,
};
use fips204::{
    ml_dsa_65,
    traits::{KeyGen, SerDes, Signer},
};

const CHAIN: &str = "tower-execution-fixture";
const IDS: [&str; 3] = ["validator-a", "validator-b", "validator-c"];
/// Blocks per tower epoch.
const E: u64 = 10;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum Kind {
    /// Ordinary v2 with the shared block meter.
    Ordinary,
    /// No ordinary profile; recovery only.
    Plain,
}
const KINDS: [Kind; 2] = [Kind::Ordinary, Kind::Plain];

/// A committee key from a fixed seed.
struct Committee {
    public: Vec<u8>,
    secret: ml_dsa_65::PrivateKey,
}
impl Committee {
    fn seeded(seed: u8) -> Self {
        let (public, secret) = ml_dsa_65::KG::keygen_from_seed(&[seed; 32]);
        Self {
            public: public.into_bytes().to_vec(),
            secret,
        }
    }
    fn id(&self) -> [u8; 32] {
        key_id(&self.public)
    }
    fn sign(&self, message: &[u8]) -> Vec<u8> {
        self.secret.try_sign(message, &[]).unwrap().to_vec()
    }
}

struct Account {
    owner: String,
    secret: Vec<u8>,
    public: Vec<u8>,
}
impl Account {
    fn new() -> Self {
        let (secret, public) = ActivePQC::keypair();
        Self {
            owner: ordinary_support::address(CHAIN, &public),
            secret,
            public,
        }
    }
}

struct Fixture {
    config: ConsensusConfig,
    genesis: Vec<u8>,
    accounts: [Account; 3],
    /// The initial committee key (seed 7).
    committee: Committee,
    /// The key a rotation introduces (seed 8).
    next: Committee,
    /// A third key, never introduced unless a test rotates to it (seed 9).
    third: Committee,
}
impl Fixture {
    /// A chain of `kind` with a tower section whose keys certify
    /// `max_key_age_epochs` epochs.
    fn new(kind: Kind, max_key_age_epochs: u64) -> Self {
        let mut fixture = Self::without_tower(kind);
        fixture.config.tower = Some(TowerConfig {
            epoch_length: E,
            initial_committee_key_hex: hex::encode(&fixture.committee.public),
            initial_effective_epoch: 0,
            max_key_age_epochs,
        });
        fixture
    }
    fn without_tower(kind: Kind) -> Self {
        let accounts = [Account::new(), Account::new(), Account::new()];
        let keys: Vec<String> = (0..2)
            .map(|_| {
                let (public, _) =
                    ml_dsa_65::KG::try_keygen_with_rng(&mut rand_core::OsRng).unwrap();
                B64.encode(public.into_bytes())
            })
            .collect();
        let allocation: Vec<_> = accounts
            .iter()
            .map(|a| {
                serde_json::json!({"address":a.owner,
                    "balances":{"udgt":"1000","udrt":"10000000"},"vesting":{"kind":"unlocked"}})
            })
            .collect();
        let delegations: Vec<_> = accounts[..2]
            .iter()
            .map(|a| serde_json::json!({"delegator":a.owner,"amount_udgt":"100"}))
            .collect();
        let positions: Vec<_> = (0..2)
            .map(|i| serde_json::json!({"owner":accounts[i].owner,"validator":IDS[i],"amount_udgt":"100"}))
            .collect();
        let validators: Vec<_> = IDS[..2]
            .iter()
            .map(|id| serde_json::json!({"address":id,"active":true,"jailed":false}))
            .collect();
        let genesis = serde_json::to_vec(&serde_json::json!({"chain_id":CHAIN,"accounts":allocation,
            "staking":{"delegations":delegations},
            "reward_v2":{"version":2,"activation_height":1,"decimals":6,"profile":"development",
                "max_validators":8,"max_positions":32,"validators":validators,"positions":positions},
            "adaptive_issuance":{"version":1,"profile":"development","decimals":6,
                "epoch_blocks":100,"initial_epoch_budget_udrt":"100000","max_recorded_epochs":8,
                "controller":{"target_ppm":500000,"shock_threshold_ppm":100000,"volatility_threshold_ppm":1000000,
                    "window_samples":2,"integral_min":-2000000,"integral_max":2000000,
                    "soft":{"proportional":0,"integral":0,"derivative":0},
                    "hard":{"proportional":0,"integral":0,"derivative":0},
                    "base_udrt":100000,"min_udrt":100000,"max_udrt":100000}}}))
        .unwrap();
        let operators: BTreeMap<_, _> = (0..3)
            .map(|i| (IDS[i], accounts[i].owner.as_str()))
            .collect();
        let engine_validators: Vec<_> = (0..2)
            .map(|i| {
                serde_json::json!({"pubkey_type":"ml_dsa_65",
                    "pubkey_base64":keys[i],"power":100,"reward_address":IDS[i]})
            })
            .collect();
        let mut config: ConsensusConfig = serde_json::from_value(serde_json::json!({
            "profile":"cometbft-lifecycle-local-qualification","engine":"cometbft-v0.40.0","chain_id":CHAIN,
            "app_state_sha256":hex::encode(Sha256::digest(&genesis)),"gas_price":1,
            "max_tx_bytes":65536,"max_block_bytes":1048576,"max_txs":64,"validators":engine_validators,
            "lifecycle":{"version":1,"profile":"cometbft-lifecycle-local-qualification","chain_id":CHAIN,
                "approved_operators":operators,"min_self_bond":"10","max_active":8,
                "evidence_max_age_blocks":3,"evidence_max_age_seconds":3,
                "processing_margin_blocks":1,"processing_margin_seconds":1}}))
        .unwrap();
        let publics: Vec<&[u8]> = accounts.iter().map(|a| a.public.as_slice()).collect();
        ordinary_support::enable(&mut config, &publics);
        if kind == Kind::Plain {
            config.ordinary = None;
        }
        Self {
            config,
            genesis,
            accounts,
            committee: Committee::seeded(7),
            next: Committee::seeded(8),
            third: Committee::seeded(9),
        }
    }
    fn initialized(&self, path: &std::path::Path) -> ConsensusApplication {
        let mut app =
            ConsensusApplication::open(path, self.config.clone(), self.genesis.clone()).unwrap();
        app.init_chain(CHAIN, 1, &self.genesis, &self.config.validators)
            .unwrap();
        app
    }
    /// An initialized chain with `height` empty blocks committed.
    fn chain(&self, dir: &tempfile::TempDir, height: u64) -> ConsensusApplication {
        let mut app = self.initialized(&dir.path().join("db"));
        advance(&mut app, height);
        app
    }

    /// A certificate for `epoch` at its checkpoint, signed by `signer`.
    fn certificate_by(&self, signer: &Committee, epoch: u64, digest: u8) -> CheckpointCertificate {
        signed_certificate(signer, epoch, epoch * E, block_hash(epoch * E), digest)
    }
    fn certificate(&self, epoch: u64) -> CheckpointCertificate {
        self.certificate_by(&self.committee, epoch, 2)
    }
    /// The rotation to `next` from `effective_epoch`, signed by `signer`.
    fn rotation_by(&self, signer: &Committee, effective_epoch: u64) -> CommitteeRotation {
        rotation_to(signer, &self.next.public, effective_epoch)
    }
    fn rotation(&self, effective_epoch: u64) -> CommitteeRotation {
        self.rotation_by(&self.committee, effective_epoch)
    }
    /// Two certificates for `epoch` by the initial key, for different blocks.
    fn conflict(&self, epoch: u64) -> CertificateConflict {
        CertificateConflict {
            first: self.certificate(epoch),
            second: signed_certificate(&self.committee, epoch, epoch * E, [9; 32], 2),
        }
    }
    /// The next ordinary transaction of account `index`, `ahead` nonces on.
    fn ordinary(&self, app: &ConsensusApplication, index: usize, ahead: u64) -> Vec<u8> {
        let account = &self.accounts[index];
        ordinary_support::transaction_ahead(
            app,
            &account.secret,
            &account.public,
            vec![Action::Data {
                data: format!("tower fixture {ahead}"),
            }],
            ahead,
        )
    }
}

/// The rotation to `new_key` from `effective_epoch`, signed by `signer`.
fn rotation_to(signer: &Committee, new_key: &[u8], effective_epoch: u64) -> CommitteeRotation {
    let mut rotation = CommitteeRotation {
        version: 1,
        effective_epoch,
        new_key: new_key.to_vec(),
        signer_key_id: signer.id(),
        signature: Vec::new(),
    };
    rotation.signature = signer.sign(&rotation.message(CHAIN).unwrap());
    rotation
}

fn signed_certificate(
    signer: &Committee,
    epoch: u64,
    height: u64,
    block_hash: [u8; 32],
    digest: u8,
) -> CheckpointCertificate {
    let mut certificate = CheckpointCertificate {
        version: 1,
        epoch,
        height,
        block_hash,
        digest: [digest; 32],
        key_id: signer.id(),
        signature: Vec::new(),
    };
    certificate.signature = signer.sign(&certificate.message(CHAIN).unwrap());
    certificate
}

/// The engine hash `input` gives block `height`.
fn block_hash(height: u64) -> [u8; 32] {
    hex::decode(input(height, vec![]).hash)
        .unwrap()
        .try_into()
        .unwrap()
}

fn input(height: u64, txs: Vec<Vec<u8>>) -> FinalizedBlockInput {
    FinalizedBlockInput {
        height,
        time_seconds: i64::try_from(height * 10).unwrap(),
        time_nanos: 0,
        hash: format!("{height:064x}"),
        txs,
        misbehavior: Vec::new(),
    }
}

/// Commit empty blocks until the chain is at `height`.
fn advance(app: &mut ConsensusApplication, height: u64) {
    for h in app.info().unwrap().height + 1..=height {
        commit(app, vec![]);
        assert_eq!(app.info().unwrap().height, h);
    }
}

/// Commit the next block with `txs` and return its results.
fn commit(app: &mut ConsensusApplication, txs: Vec<Vec<u8>>) -> Vec<TxResult> {
    let height = app.info().unwrap().height + 1;
    let result = app.finalize_block(input(height, txs)).unwrap();
    app.commit().unwrap();
    result.tx_results
}

/// The typed outer transport of a tower transaction.
fn transport(tx: &TowerTx) -> Vec<u8> {
    let (kind, bytes) = match tx {
        TowerTx::Certificate(c) => ("checkpoint_certificate", c.encode()),
        TowerTx::Rotation(r) => ("committee_rotation", r.encode()),
        TowerTx::Conflict(c) => ("certificate_conflict", c.encode()),
    };
    serde_json::to_vec(&serde_json::json!({"type": kind, "envelope_base64": B64.encode(bytes)}))
        .unwrap()
}
fn cert(c: CheckpointCertificate) -> Vec<u8> {
    transport(&TowerTx::Certificate(c))
}
fn rot(r: CommitteeRotation) -> Vec<u8> {
    transport(&TowerTx::Rotation(r))
}
fn conflict(c: CertificateConflict) -> Vec<u8> {
    transport(&TowerTx::Conflict(c))
}

/// What the next block does with `txs`, without committing it.
fn executed(app: &ConsensusApplication, txs: Vec<Vec<u8>>) -> Vec<TxResult> {
    let height = app.info().unwrap().height + 1;
    app.prepare(input(height, txs))
        .unwrap()
        .record
        .result
        .tx_results
}

/// What the proposal builder selects for the next block from `txs`.
fn proposed(app: &ConsensusApplication, txs: Vec<Vec<u8>>) -> Vec<Vec<u8>> {
    let height = app.info().unwrap().height + 1;
    app.prepare_proposal(height, i64::try_from(height * 10).unwrap(), 0, txs, 1 << 20)
        .unwrap()
}

/// The verdict of CheckTx, recheck, the proposal builder and block execution
/// on one transaction: all must agree, and the result is returned.
fn verdict(app: &ConsensusApplication, raw: &[u8]) -> TxResult {
    let checked = app.check_tx(raw);
    // Mempool recheck admits it again, as CheckTx does.
    assert_eq!(
        app.recheck_ordinary_admission(raw),
        checked,
        "recheck differs"
    );
    let executed = executed(app, vec![raw.to_vec()]);
    assert_eq!(executed.len(), 1);
    assert_eq!(checked, executed[0], "CheckTx and execution differ");
    let selected = proposed(app, vec![raw.to_vec()]);
    assert_eq!(
        selected.contains(&raw.to_vec()),
        checked.code == 0,
        "the proposal builder differs: {checked:?}"
    );
    checked
}

fn rejected(result: &TxResult, rule: &str) {
    assert_eq!(
        (
            result.code,
            result.log.as_str(),
            result.gas_used,
            result.gas_wanted
        ),
        (1, rule, 0, 0),
        "{result:?}"
    );
}
fn accepted(result: &TxResult) {
    assert_eq!(
        (result.code, result.gas_used, result.gas_wanted),
        (0, 0, 0),
        "{result:?}"
    );
}

fn status(app: &ConsensusApplication) -> TowerStatus {
    TowerView::committed(&app.storage)
        .status()
        .unwrap()
        .unwrap()
}
fn key_record(app: &ConsensusApplication) -> CommitteeKeyRecord {
    TowerView::committed(&app.storage)
        .key_record()
        .unwrap()
        .unwrap()
}
/// The complete history check passes.
fn history_ok(app: &ConsensusApplication) {
    verify_recovery_with(&HistoryRead::new(&app.storage)).unwrap();
}

/// Run `body` on a fresh chain of each kind at `height`.
fn each_kind(
    max_key_age_epochs: u64,
    height: u64,
    body: impl Fn(&Fixture, &mut ConsensusApplication),
) {
    for kind in KINDS {
        let fixture = Fixture::new(kind, max_key_age_epochs);
        let dir = tempfile::tempdir().unwrap();
        let mut app = fixture.chain(&dir, height);
        body(&fixture, &mut app);
    }
}

#[test]
fn admits_valid_certificate_and_advances_status() {
    each_kind(4, 11, |f, app| {
        let certificate = f.certificate(1);
        let results = commit(app, vec![cert(certificate.clone())]);
        accepted(&results[0]);
        assert_eq!(
            status(app),
            TowerStatus {
                schema: 1,
                certified_height: 10,
                last_certified_epoch: Some(1),
                frozen: false,
            }
        );
        assert_eq!(
            TowerView::committed(&app.storage).certificate(1).unwrap(),
            Some(certificate)
        );
        assert!(app.storage.db.get(certificate_key(1)).unwrap().is_some());
        history_ok(app);
        app.info().unwrap();
    });
}

/// Without a tower section the transport never reaches admission (Ruling
/// R31); admission itself still refuses as `TOWER_INACTIVE`.
#[test]
fn rejects_tower_inactive() {
    let fixture = Fixture::without_tower(Kind::Plain);
    let dir = tempfile::tempdir().unwrap();
    let app = fixture.chain(&dir, 11);
    let view = TowerView::committed(&app.storage);
    let tx = TowerTx::Certificate(fixture.certificate(1));
    assert_eq!(
        admit(None, CHAIN, &view, 11, &tx, None).unwrap(),
        Err(crate::runtime::governance_store::Rule(TOWER_INACTIVE))
    );
}

#[test]
fn rejects_tower_version() {
    each_kind(4, 11, |f, app| {
        let mut certificate = f.certificate(1);
        certificate.version = 2;
        rejected(&verdict(app, &cert(certificate)), TOWER_VERSION);
        let mut rotation = f.rotation(2);
        rotation.version = 2;
        rejected(&verdict(app, &rot(rotation)), TOWER_VERSION);
    });
}

#[test]
fn rejects_tower_height() {
    each_kind(4, 11, |f, app| {
        // Not the epoch's checkpoint height.
        let off = signed_certificate(&f.committee, 1, 11, block_hash(11), 2);
        rejected(&verdict(app, &cert(off)), TOWER_HEIGHT);
        // Not yet two blocks behind the block executing it.
        let ahead = signed_certificate(&f.committee, 2, 20, [1; 32], 2);
        rejected(&verdict(app, &cert(ahead)), TOWER_HEIGHT);
        // epoch * E overflows.
        let overflow = signed_certificate(&f.committee, u64::MAX, 0, [1; 32], 2);
        rejected(&verdict(app, &cert(overflow)), TOWER_HEIGHT);
    });
}

#[test]
fn rejects_tower_epoch_stale() {
    each_kind(4, 11, |f, app| {
        accepted(&commit(app, vec![cert(f.certificate(1))])[0]);
        let again = f.certificate_by(&f.committee, 1, 3);
        rejected(&verdict(app, &cert(again)), TOWER_EPOCH_STALE);
    });
}

#[test]
fn rejects_tower_block_hash() {
    each_kind(4, 11, |f, app| {
        let wrong = signed_certificate(&f.committee, 1, 10, [9; 32], 2);
        rejected(&verdict(app, &cert(wrong)), TOWER_BLOCK_HASH);
    });
}

#[test]
fn rejects_tower_key() {
    each_kind(4, 11, |f, app| {
        // A key that is not the committee's.
        let other = f.certificate_by(&f.next, 1, 2);
        rejected(&verdict(app, &cert(other)), TOWER_KEY);
        // A rotation signed by a key that is not the current one.
        rejected(&verdict(app, &rot(f.rotation_by(&f.next, 2))), TOWER_KEY);
    });
}

/// Ruling R16: the key `key_for_epoch` selects certifies nothing before its
/// own effective epoch. A re-anchor is how a key comes to be current with a
/// first epoch ahead of the certified ones (the engine-level case is
/// `certificate_before_reanchored_key_effective_epoch_rejected`); here the
/// records are staged directly and `admit` is called on them.
#[test]
fn certificate_before_current_key_effective_epoch_rejected() {
    let f = Fixture::new(Kind::Plain, 4);
    let dir = tempfile::tempdir().unwrap();
    let storage = Arc::new(Storage::open(dir.path().join("db")).unwrap());
    let mut staged = Settlement::new(storage.clone());
    for epoch in 1..=4 {
        stage(
            &mut staged,
            &checkpoint_key(epoch * E),
            block_hash(epoch * E).to_vec(),
        );
    }
    crate::tower_state::stage_key_record(
        &mut staged,
        &CommitteeKeyRecord {
            schema: 1,
            current: f.next.public.clone(),
            current_effective_epoch: 3,
            floor_epoch: 0,
            pending: None,
        },
    )
    .unwrap();
    let view = TowerView::new(&storage, &staged);
    let tower = f.config.tower.as_ref();
    let admit_epoch = |signer: &Committee, epoch: u64| {
        let tx = TowerTx::Certificate(f.certificate_by(signer, epoch, 2));
        admit(tower, CHAIN, &view, 41, &tx, None).unwrap()
    };
    let key = Err(crate::runtime::governance_store::Rule(TOWER_KEY));
    // The new key may not certify epochs 1 and 2, before its epoch 3, and
    // the old key is not current.
    for epoch in [1, 2] {
        assert_eq!(admit_epoch(&f.next, epoch), key, "{epoch}");
    }
    assert_eq!(admit_epoch(&f.committee, 3), key);
    assert_eq!(admit_epoch(&f.next, 3), Ok(()));
    assert_eq!(admit_epoch(&f.next, 4), Ok(()));
}

#[test]
fn rejects_tower_key_expired() {
    // A key certifies `max_key_age_epochs` epochs from its effective epoch 0.
    each_kind(1, 11, |f, app| {
        rejected(&verdict(app, &cert(f.certificate(1))), TOWER_KEY_EXPIRED);
    });
}

#[test]
fn rejects_tower_frozen() {
    each_kind(4, 11, |f, app| {
        accepted(&commit(app, vec![conflict(f.conflict(1))])[0]);
        rejected(&verdict(app, &cert(f.certificate(1))), TOWER_FROZEN);
        rejected(&verdict(app, &rot(f.rotation(2))), TOWER_FROZEN);
    });
}

#[test]
fn rejects_tower_signature() {
    each_kind(4, 11, |f, app| {
        let mut certificate = f.certificate(1);
        certificate.signature[0] ^= 1;
        rejected(&verdict(app, &cert(certificate)), TOWER_SIGNATURE);
        let mut rotation = f.rotation(2);
        rotation.signature[0] ^= 1;
        rejected(&verdict(app, &rot(rotation)), TOWER_SIGNATURE);
    });
}

#[test]
fn rejects_tower_rotation_epoch() {
    each_kind(4, 11, |f, app| {
        // Not after the current key's effective epoch 0.
        rejected(&verdict(app, &rot(f.rotation(0))), TOWER_ROTATION_EPOCH);
        accepted(&commit(app, vec![cert(f.certificate(1))])[0]);
        // Not after the last certified epoch.
        rejected(&verdict(app, &rot(f.rotation(1))), TOWER_ROTATION_EPOCH);
        accepted(&commit(app, vec![rot(f.rotation(3))])[0]);
        // A key is already pending.
        let another = rotation_to(&f.committee, &f.third.public, 4);
        rejected(&verdict(app, &rot(another)), TOWER_ROTATION_EPOCH);
    });
}

#[test]
fn rejects_tower_not_a_conflict() {
    each_kind(4, 11, |f, app| {
        let same_block = CertificateConflict {
            first: f.certificate(1),
            second: f.certificate_by(&f.committee, 1, 3),
        };
        rejected(&verdict(app, &conflict(same_block)), TOWER_NOT_A_CONFLICT);
        let other_epoch = CertificateConflict {
            first: f.certificate(1),
            second: signed_certificate(&f.committee, 2, 20, [9; 32], 2),
        };
        rejected(&verdict(app, &conflict(other_epoch)), TOWER_NOT_A_CONFLICT);
        // Signed by a key the registry does not hold.
        let unknown = CertificateConflict {
            first: f.certificate_by(&f.next, 1, 2),
            second: signed_certificate(&f.next, 1, 10, [9; 32], 2),
        };
        rejected(&verdict(app, &conflict(unknown)), TOWER_NOT_A_CONFLICT);
        // One signature does not verify.
        let mut forged = f.conflict(1);
        forged.second.signature[0] ^= 1;
        rejected(&verdict(app, &conflict(forged)), TOWER_NOT_A_CONFLICT);
        // Different key ids.
        let mixed = CertificateConflict {
            first: f.certificate(1),
            second: signed_certificate(&f.next, 1, 10, [9; 32], 2),
        };
        rejected(&verdict(app, &conflict(mixed)), TOWER_NOT_A_CONFLICT);
    });
}

/// Review Focus 2: the certificate for height h is refused in block h + 1
/// and admitted in block h + 2.
#[test]
fn certificate_in_block_h_plus_1_rejected_then_h_plus_2_accepted() {
    each_kind(4, 10, |f, app| {
        let raw = cert(f.certificate(1));
        rejected(&verdict(app, &raw), TOWER_HEIGHT);
        rejected(&commit(app, vec![raw.clone()])[0], TOWER_HEIGHT);
        assert_eq!(app.info().unwrap().height, 11);
        accepted(&verdict(app, &raw));
        accepted(&commit(app, vec![raw])[0]);
        assert_eq!(status(app).last_certified_epoch, Some(1));
    });
}

/// Review Focus 3: the builder keeps the first of two valid certificates for
/// one epoch.
#[test]
fn proposal_builder_keeps_one_certificate_per_epoch() {
    each_kind(4, 11, |f, app| {
        let first = cert(f.certificate(1));
        let second = cert(f.certificate_by(&f.committee, 1, 3));
        accepted(&app.check_tx(&first));
        accepted(&app.check_tx(&second));
        assert_eq!(
            proposed(app, vec![first.clone(), second.clone()]),
            vec![first.clone()]
        );
        assert_eq!(proposed(app, vec![second.clone(), first]), vec![second]);
    });
}

/// Review Focus 3: a proposer that includes both anyway proposes a valid
/// block; the second certificate is refused when it executes.
#[test]
fn foreign_block_with_two_certificates_executes_first_only() {
    each_kind(4, 11, |f, app| {
        let certificate = f.certificate(1);
        let first = cert(certificate.clone());
        let second = cert(f.certificate_by(&f.committee, 1, 3));
        let txs = vec![first, second];
        assert!(app.process_proposal(input(12, txs.clone())).unwrap());
        let results = executed(app, txs.clone());
        assert_eq!(
            results.iter().map(|r| r.code).collect::<Vec<_>>(),
            vec![0, 1]
        );
        rejected(&results[1], TOWER_EPOCH_STALE);
        let committed = commit(app, txs);
        assert_eq!(committed, results);
        assert_eq!(
            TowerView::committed(&app.storage).certificate(1).unwrap(),
            Some(certificate)
        );
        history_ok(app);
    });
}

/// Every case above gets the same result from CheckTx and block execution,
/// and the proposal builder selects exactly the accepted ones.
#[test]
fn checktx_and_finalize_agree() {
    for kind in KINDS {
        // Inactive chains: see
        // tower_kinds_without_a_tower_section_are_unsupported_transports.
        // Expired.
        let short = Fixture::new(kind, 1);
        let dir = tempfile::tempdir().unwrap();
        let app = short.chain(&dir, 11);
        rejected(
            &verdict(&app, &cert(short.certificate(1))),
            TOWER_KEY_EXPIRED,
        );

        let f = Fixture::new(kind, 4);
        let dir = tempfile::tempdir().unwrap();
        // A fresh chain at the first certifiable epoch: block 12 is the first
        // that may carry the certificate for height 10.
        let mut app = f.chain(&dir, 11);
        accepted(&verdict(&app, &cert(f.certificate(1))));
        let mut version = f.certificate(1);
        version.version = 2;
        let mut signature = f.certificate(1);
        signature.signature[0] ^= 1;
        let cases: Vec<(Vec<u8>, Option<&str>)> = vec![
            (cert(version), Some(TOWER_VERSION)),
            (
                cert(signed_certificate(&f.committee, 1, 11, block_hash(11), 2)),
                Some(TOWER_HEIGHT),
            ),
            (cert(f.certificate(2)), Some(TOWER_HEIGHT)),
            (
                cert(signed_certificate(&f.committee, 1, 10, [9; 32], 2)),
                Some(TOWER_BLOCK_HASH),
            ),
            (cert(f.certificate_by(&f.next, 1, 2)), Some(TOWER_KEY)),
            (cert(signature), Some(TOWER_SIGNATURE)),
            (rot(f.rotation(0)), Some(TOWER_ROTATION_EPOCH)),
            (rot(f.rotation_by(&f.next, 2)), Some(TOWER_KEY)),
            (rot(f.rotation(2)), None),
            (
                conflict(CertificateConflict {
                    first: f.certificate(1),
                    second: f.certificate_by(&f.committee, 1, 3),
                }),
                Some(TOWER_NOT_A_CONFLICT),
            ),
            (conflict(f.conflict(1)), None),
        ];
        for (raw, rule) in &cases {
            let result = verdict(&app, raw);
            match rule {
                Some(rule) => rejected(&result, rule),
                None => accepted(&result),
            }
        }
        // Stale, after epoch 1 is certified.
        accepted(&commit(&mut app, vec![cert(f.certificate(1))])[0]);
        rejected(
            &verdict(&app, &cert(f.certificate_by(&f.committee, 1, 3))),
            TOWER_EPOCH_STALE,
        );
        // Frozen, after a conflict.
        accepted(&commit(&mut app, vec![conflict(f.conflict(1))])[0]);
        advance(&mut app, 21);
        rejected(&verdict(&app, &cert(f.certificate(2))), TOWER_FROZEN);
        history_ok(&app);
    }
}

/// CheckTx and the proposal builder do not run `record_checkpoint`; before
/// block 1 the status and key are absent and read as their initial values.
#[test]
fn absent_tower_records_read_as_their_initial_values() {
    for kind in KINDS {
        let f = Fixture::new(kind, 4);
        let dir = tempfile::tempdir().unwrap();
        let mut app = f.chain(&dir, 0);
        assert!(TowerView::committed(&app.storage)
            .status()
            .unwrap()
            .is_none());
        let raw = rot(f.rotation(2));
        accepted(&verdict(&app, &raw));
        rejected(&verdict(&app, &rot(f.rotation(0))), TOWER_ROTATION_EPOCH);
        rejected(&verdict(&app, &rot(f.rotation_by(&f.next, 2))), TOWER_KEY);
        accepted(&commit(&mut app, vec![raw])[0]);
        assert_eq!(key_record(&app).pending, Some((f.next.public.clone(), 2)));
    }
    // `admit` alone, on a view with a checkpoint and nothing else.
    let f = Fixture::new(Kind::Plain, 4);
    let dir = tempfile::tempdir().unwrap();
    let storage = Arc::new(Storage::open(dir.path().join("db")).unwrap());
    let mut staged = Settlement::new(storage.clone());
    stage(&mut staged, &checkpoint_key(10), block_hash(10).to_vec());
    let view = TowerView::new(&storage, &staged);
    let tower = f.config.tower.as_ref();
    let tx = TowerTx::Certificate(f.certificate(1));
    assert_eq!(admit(tower, CHAIN, &view, 11, &tx, None).unwrap(), Ok(()));
    assert_eq!(
        admit(None, CHAIN, &view, 11, &tx, None).unwrap(),
        Err(crate::runtime::governance_store::Rule(TOWER_INACTIVE))
    );
}

#[test]
fn rotation_then_certificate_uses_new_key_and_promotes() {
    each_kind(4, 11, |f, app| {
        let rotation = f.rotation(2);
        accepted(&commit(app, vec![rot(rotation.clone())])[0]);
        let record = key_record(app);
        assert_eq!(record.current, f.committee.public);
        assert_eq!(record.pending, Some((f.next.public.clone(), 2)));
        assert_eq!(
            TowerView::committed(&app.storage)
                .rotation(&f.next.id())
                .unwrap(),
            Some(rotation)
        );
        assert!(app
            .storage
            .db
            .get(rotation_key(&f.next.id()))
            .unwrap()
            .is_some());
        // Epoch 1 is still the current key's; the pending key is not promoted.
        rejected(
            &verdict(app, &cert(f.certificate_by(&f.next, 1, 2))),
            TOWER_KEY,
        );
        accepted(&commit(app, vec![cert(f.certificate(1))])[0]);
        assert_eq!(key_record(app).pending, Some((f.next.public.clone(), 2)));
        advance(app, 21);
        // Epoch 2 is the new key's.
        rejected(&verdict(app, &cert(f.certificate(2))), TOWER_KEY);
        accepted(&commit(app, vec![cert(f.certificate_by(&f.next, 2, 2))])[0]);
        assert_eq!(
            key_record(app),
            CommitteeKeyRecord {
                schema: 1,
                current: f.next.public.clone(),
                current_effective_epoch: 2,
                floor_epoch: 0,
                pending: None,
            }
        );
        assert_eq!(status(app).last_certified_epoch, Some(2));
        // The new key is current and has its rotation record: a conflict it
        // signed is provable.
        advance(app, 31);
        let by_new = CertificateConflict {
            first: f.certificate_by(&f.next, 3, 2),
            second: signed_certificate(&f.next, 3, 30, [9; 32], 2),
        };
        accepted(&verdict(app, &conflict(by_new)));
        history_ok(app);
    });
}

#[test]
fn conflict_freezes_and_blocks_certificates() {
    each_kind(4, 11, |f, app| {
        accepted(&commit(app, vec![cert(f.certificate(1))])[0]);
        // A conflict for an epoch already certified still freezes.
        accepted(&commit(app, vec![conflict(f.conflict(1))])[0]);
        assert!(status(app).frozen);
        assert_eq!(status(app).last_certified_epoch, Some(1));
        advance(app, 21);
        rejected(&verdict(app, &cert(f.certificate(2))), TOWER_FROZEN);
        rejected(&commit(app, vec![cert(f.certificate(2))])[0], TOWER_FROZEN);
        // Ruling R27: frozen, further evidence is refused uncounted.
        rejected(&verdict(app, &conflict(f.conflict(2))), TOWER_FROZEN);
        history_ok(app);
    });
    // A conflict signed by the pending key is provable too.
    each_kind(4, 11, |f, app| {
        accepted(&commit(app, vec![rot(f.rotation(3))])[0]);
        let by_pending = CertificateConflict {
            first: signed_certificate(&f.next, 3, 30, [1; 32], 2),
            second: signed_certificate(&f.next, 3, 30, [9; 32], 2),
        };
        accepted(&verdict(app, &conflict(by_pending)));
    });
}

/// Each verification counts against the shared block signature budget; a
/// block over it is refused as for any other transaction, and the builder
/// leaves the certificate out.
#[test]
fn counts_signature_checks() {
    let mut f = Fixture::new(Kind::Ordinary, 4);
    let limit = 2;
    f.config
        .ordinary
        .as_mut()
        .unwrap()
        .fee_profile
        .max_block_signature_checks = limit;
    let dir = tempfile::tempdir().unwrap();
    let mut app = f.chain(&dir, 11);
    let ordinary: Vec<Vec<u8>> = (0..limit).map(|i| f.ordinary(&app, 0, i)).collect();
    let certificate = cert(f.certificate(1));
    let mut full = ordinary.clone();
    full.push(certificate.clone());
    assert!(!app.process_proposal(input(12, full.clone())).unwrap());
    assert!(app.prepare(input(12, full.clone())).is_err());
    assert_eq!(proposed(&app, full), ordinary);
    // Offered first, the certificate still waits for the ordinary
    // transactions: the builder must not spend the budget they need.
    let mut first = vec![certificate.clone()];
    first.extend(ordinary.iter().cloned());
    assert_eq!(proposed(&app, first), ordinary);
    // A conflict counts two.
    let one = vec![ordinary[0].clone(), conflict(f.conflict(1))];
    assert!(!app.process_proposal(input(12, one.clone())).unwrap());
    assert_eq!(proposed(&app, one), vec![ordinary[0].clone()]);
    // Within the budget both run.
    let fits = vec![ordinary[0].clone(), certificate];
    assert_eq!(proposed(&app, fits.clone()), fits);
    let results = commit(&mut app, fits);
    assert_eq!(results[0].code, 0, "{results:?}");
    accepted(&results[1]);
}

#[test]
fn skipped_epoch_is_allowed() {
    each_kind(4, 11, |f, app| {
        accepted(&commit(app, vec![cert(f.certificate(1))])[0]);
        advance(app, 31);
        accepted(&commit(app, vec![cert(f.certificate(3))])[0]);
        assert_eq!(
            status(app),
            TowerStatus {
                schema: 1,
                certified_height: 30,
                last_certified_epoch: Some(3),
                frozen: false,
            }
        );
        // The skipped epoch can no longer be certified.
        rejected(&verdict(app, &cert(f.certificate(2))), TOWER_EPOCH_STALE);
        history_ok(app);
    });
}

#[test]
fn transport_decodes_each_kind_and_refuses_malformed_envelopes() {
    let f = Fixture::new(Kind::Plain, 4);
    let certificate = f.certificate(1);
    let rotation = f.rotation(2);
    let pair = f.conflict(1);
    assert_eq!(
        decode_tower("checkpoint_certificate", &certificate.encode()).unwrap(),
        TowerTx::Certificate(certificate.clone())
    );
    assert_eq!(
        decode_tower("committee_rotation", &rotation.encode()).unwrap(),
        TowerTx::Rotation(rotation.clone())
    );
    assert_eq!(
        decode_tower("certificate_conflict", &pair.encode()).unwrap(),
        TowerTx::Conflict(pair.clone())
    );
    // Wrong lengths, and one kind's bytes under another kind.
    assert!(decode_tower("checkpoint_certificate", &rotation.encode()).is_err());
    assert!(decode_tower("committee_rotation", &certificate.encode()).is_err());
    assert!(decode_tower("certificate_conflict", &certificate.encode()).is_err());
    assert!(decode_tower("unknown", &certificate.encode()).is_err());
    // A version-2 certificate decodes, so admission can refuse it.
    let mut version = certificate.clone();
    version.version = 2;
    assert_eq!(
        decode_tower("checkpoint_certificate", &version.encode()).unwrap(),
        TowerTx::Certificate(version)
    );
    // The transport is the typed outer JSON with canonical base64.
    let raw = cert(certificate.clone());
    assert!(matches!(
        wire(&f.config, &raw),
        Ok(WireTransaction::Tower(TowerTx::Certificate(c))) if c == certificate
    ));
    let noncanonical = serde_json::to_vec(&serde_json::json!({
        "type": "checkpoint_certificate",
        "envelope_base64": format!("{}\n", B64.encode(certificate.encode())),
    }))
    .unwrap();
    assert!(wire(&f.config, &noncanonical).is_err());
}

// Fix round 1: key reuse, rotation bounds and key spans (Rulings R11, R12).

fn span(app: &ConsensusApplication, key: &Committee) -> Option<KeySpan> {
    TowerView::committed(&app.storage).span(&key.id()).unwrap()
}

/// Rotate to `next` from epoch 2, certify epoch 1 with the initial key, then
/// certify epoch 2 with `next`, which promotes it. The chain ends at 22.
fn rotate_and_promote(f: &Fixture, app: &mut ConsensusApplication) {
    accepted(&commit(app, vec![rot(f.rotation(2))])[0]);
    accepted(&commit(app, vec![cert(f.certificate(1))])[0]);
    advance(app, 21);
    accepted(&commit(app, vec![cert(f.certificate_by(&f.next, 2, 2))])[0]);
    assert_eq!(key_record(app).current, f.next.public);
}

#[test]
fn rejects_rotation_to_current_key() {
    each_kind(4, 11, |f, app| {
        let to_self = rotation_to(&f.committee, &f.committee.public, 2);
        rejected(&verdict(app, &rot(to_self)), TOWER_ROTATION_KEY_REUSED);
    });
    // Also before block 1, when the key is read from the configuration.
    for kind in KINDS {
        let f = Fixture::new(kind, 4);
        let dir = tempfile::tempdir().unwrap();
        let app = f.chain(&dir, 0);
        let to_self = rotation_to(&f.committee, &f.committee.public, 2);
        rejected(&verdict(&app, &rot(to_self)), TOWER_ROTATION_KEY_REUSED);
    }
}

#[test]
fn rejects_rotation_to_pending_key() {
    each_kind(4, 11, |f, app| {
        accepted(&commit(app, vec![rot(f.rotation(2))])[0]);
        // Reuse is checked before the pending-key rule.
        rejected(
            &verdict(app, &rot(f.rotation(3))),
            TOWER_ROTATION_KEY_REUSED,
        );
    });
}

#[test]
fn rejects_rotation_to_a_retired_key() {
    each_kind(4, 11, |f, app| {
        rotate_and_promote(f, app);
        // The initial key is retired; rotating back to it is refused.
        let back = rotation_to(&f.next, &f.committee.public, 3);
        rejected(&verdict(app, &rot(back)), TOWER_ROTATION_KEY_REUSED);
        accepted(&verdict(
            app,
            &rot(rotation_to(&f.next, &f.third.public, 3)),
        ));
    });
}

#[test]
fn rejects_rotation_beyond_current_key_expiry() {
    // The current key certifies epochs 0..4; a rotation may take effect at 4
    // at the latest.
    each_kind(4, 11, |f, app| {
        rejected(&verdict(app, &rot(f.rotation(5))), TOWER_ROTATION_EPOCH);
        rejected(
            &verdict(app, &rot(f.rotation(u64::MAX))),
            TOWER_ROTATION_EPOCH,
        );
        accepted(&verdict(app, &rot(f.rotation(4))));
    });
}

#[test]
fn conflict_by_genesis_key_after_rotation_is_provable() {
    each_kind(4, 11, |f, app| {
        rotate_and_promote(f, app);
        // The initial key certified epochs 0 and 1; its bytes now come from
        // the configuration.
        assert_eq!(
            span(app, &f.committee),
            Some(KeySpan {
                schema: 1,
                effective_epoch: 0,
                until_epoch: Some(2),
            })
        );
        accepted(&verdict(app, &conflict(f.conflict(1))));
        accepted(&commit(app, vec![conflict(f.conflict(1))])[0]);
        assert!(status(app).frozen);
        history_ok(app);
    });
}

#[test]
fn conflict_by_retired_key_outside_its_window_rejected() {
    each_kind(4, 11, |f, app| {
        rotate_and_promote(f, app);
        // Epoch 2 belongs to the new key.
        let late = CertificateConflict {
            first: signed_certificate(&f.committee, 2, 20, [1; 32], 2),
            second: signed_certificate(&f.committee, 2, 20, [9; 32], 2),
        };
        rejected(&verdict(app, &conflict(late)), TOWER_NOT_A_CONFLICT);
        // And epoch 1 was before the new key's span.
        let early = CertificateConflict {
            first: signed_certificate(&f.next, 1, 10, [1; 32], 2),
            second: signed_certificate(&f.next, 1, 10, [9; 32], 2),
        };
        rejected(&verdict(app, &conflict(early)), TOWER_NOT_A_CONFLICT);
        let inside = CertificateConflict {
            first: signed_certificate(&f.next, 2, 20, [1; 32], 2),
            second: signed_certificate(&f.next, 2, 20, [9; 32], 2),
        };
        accepted(&verdict(app, &conflict(inside)));
    });
}

#[test]
fn span_written_and_closed_on_promotion() {
    each_kind(4, 0, |f, app| {
        assert_eq!(span(app, &f.committee), None);
        // Block 1 initialises the tower and the initial key's span.
        advance(app, 11);
        assert_eq!(span(app, &f.committee), Some(KeySpan::open(0)));
        assert_eq!(span(app, &f.next), None);
        accepted(&commit(app, vec![rot(f.rotation(2))])[0]);
        assert_eq!(span(app, &f.next), Some(KeySpan::open(2)));
        assert_eq!(span(app, &f.committee), Some(KeySpan::open(0)));
        // Certifying epoch 1 with the initial key does not promote.
        accepted(&commit(app, vec![cert(f.certificate(1))])[0]);
        assert_eq!(span(app, &f.committee), Some(KeySpan::open(0)));
        advance(app, 21);
        accepted(&commit(app, vec![cert(f.certificate_by(&f.next, 2, 2))])[0]);
        assert_eq!(span(app, &f.committee).unwrap().until_epoch, Some(2));
        assert_eq!(span(app, &f.next), Some(KeySpan::open(2)));
        assert!(app
            .storage
            .db
            .get(span_key(&f.next.id()))
            .unwrap()
            .is_some());
        history_ok(app);
    });
}

/// A conflict and a rotation in one proposal before block 1: the builder
/// stages the initial span with the initial records, as block 1 will.
#[test]
fn spans_before_block_1_agree_with_execution() {
    for kind in KINDS {
        let f = Fixture::new(kind, 4);
        let dir = tempfile::tempdir().unwrap();
        let mut app = f.chain(&dir, 0);
        accepted(&verdict(&app, &conflict(f.conflict(1))));
        let txs = vec![rot(f.rotation(2)), conflict(f.conflict(1))];
        assert_eq!(proposed(&app, txs.clone()), txs);
        let results = commit(&mut app, txs);
        accepted(&results[0]);
        accepted(&results[1]);
    }
}

#[test]
fn history_check_accepts_span_records() {
    each_kind(4, 11, |f, app| {
        rotate_and_promote(f, app);
        history_ok(app);
        let tower = f.config.tower.as_ref().unwrap();
        for key in [&f.committee, &f.next] {
            let raw = app.storage.db.get(span_key(&key.id())).unwrap().unwrap();
            assert_eq!(
                crate::tower_state::check_entry(tower, span_key(&key.id()).as_bytes(), &raw)
                    .unwrap(),
                crate::tower_state::Entry::Span
            );
        }
    });
}

#[test]
fn history_check_refuses_a_malformed_span() {
    let f = Fixture::new(Kind::Plain, 4);
    let tower = f.config.tower.as_ref().unwrap();
    let key = span_key(&f.committee.id());
    let values: [&[u8]; 4] = [
        b"{}",
        br#"{"schema":2,"effective_epoch":0,"until_epoch":null}"#,
        br#"{"schema":1,"effective_epoch":3,"until_epoch":2}"#,
        br#"{"schema":1, "effective_epoch":0,"until_epoch":null}"#,
    ];
    for value in values {
        assert!(crate::tower_state::check_entry(tower, key.as_bytes(), value).is_err());
    }
    let upper = format!("consensus:tower:v1:span:{}", "AB".repeat(32));
    let good = KeySpan::open(0).encode().unwrap();
    assert!(crate::tower_state::check_entry(tower, upper.as_bytes(), &good).is_err());
    // Through the complete history check of a committed chain.
    let dir = tempfile::tempdir().unwrap();
    let app = f.chain(&dir, 2);
    history_ok(&app);
    app.storage.db.put(&key, b"{}").unwrap();
    let error = verify_recovery_with(&HistoryRead::new(&app.storage))
        .err()
        .map(|e| format!("{e:#}"))
        .unwrap_or_default();
    assert!(error.contains("Tower span"), "{error}");
}

/// What a tower query returns on the committed chain.
fn tower_query(
    app: &ConsensusApplication,
    request: QueryRequest<'_>,
) -> anyhow::Result<serde_json::Value> {
    app.query_at(request, 0).map(|(_, value)| value)
}
fn tower_status_view(
    key: &Committee,
    certified_height: u64,
    last_certified_epoch: Option<u64>,
    frozen: bool,
) -> serde_json::Value {
    // The fixture's lifecycle: evidence ages 3 blocks and 3 seconds, margins
    // 1 and 1.
    serde_json::json!({
        "certified_height": certified_height,
        "last_certified_epoch": last_certified_epoch,
        "frozen": frozen,
        "key_id_hex": hex::encode(key.id()),
        "epoch_length": E,
        "evidence_horizon_blocks": 4,
        "evidence_horizon_seconds": 4,
    })
}

#[test]
fn status_query_reports_progress() {
    each_kind(4, 11, |f, app| {
        let view = |h, e, frozen| tower_status_view(&f.committee, h, e, frozen);
        assert_eq!(
            tower_query(app, QueryRequest::TowerStatus).unwrap(),
            view(0, None, false)
        );
        accepted(&commit(app, vec![cert(f.certificate(1))])[0]);
        assert_eq!(
            tower_query(app, QueryRequest::TowerStatus).unwrap(),
            view(10, Some(1), false)
        );
        accepted(&commit(app, vec![conflict(f.conflict(1))])[0]);
        assert_eq!(
            tower_query(app, QueryRequest::TowerStatus).unwrap(),
            view(10, Some(1), true)
        );
    });
    // The current key is the one in force, not a pending one.
    each_kind(4, 11, |f, app| {
        accepted(&commit(app, vec![rot(f.rotation(2))])[0]);
        assert_eq!(
            tower_query(app, QueryRequest::TowerStatus).unwrap()["key_id_hex"],
            hex::encode(f.committee.id())
        );
        accepted(&commit(app, vec![cert(f.certificate(1))])[0]);
        advance(app, 21);
        accepted(&commit(app, vec![cert(f.certificate_by(&f.next, 2, 2))])[0]);
        assert_eq!(
            tower_query(app, QueryRequest::TowerStatus).unwrap(),
            tower_status_view(&f.next, 20, Some(2), false)
        );
    });
}

fn tower_keys_view(
    current: &Committee,
    current_effective_epoch: u64,
    pending: Option<(&Committee, u64)>,
) -> serde_json::Value {
    serde_json::json!({
        "current_key_id_hex": hex::encode(current.id()),
        "current_effective_epoch": current_effective_epoch,
        "floor_epoch": 0,
        "pending": pending.map(|(key, from)| serde_json::json!({
            "key_id_hex": hex::encode(key.id()),
            "effective_epoch": from,
        })),
        "max_key_age_epochs": 4,
    })
}

/// The key schedule follows a rotation: pending from its effective epoch,
/// current once the new key certifies.
#[test]
fn keys_query_reports_schedule() {
    let keys = |app: &ConsensusApplication| tower_query(app, QueryRequest::TowerKeys).unwrap();
    each_kind(4, 11, |f, app| {
        assert_eq!(keys(app), tower_keys_view(&f.committee, 0, None));
        accepted(&commit(app, vec![rot(f.rotation(2))])[0]);
        assert_eq!(
            keys(app),
            tower_keys_view(&f.committee, 0, Some((&f.next, 2)))
        );
        accepted(&commit(app, vec![cert(f.certificate(1))])[0]);
        advance(app, 21);
        accepted(&commit(app, vec![cert(f.certificate_by(&f.next, 2, 2))])[0]);
        assert_eq!(keys(app), tower_keys_view(&f.next, 2, None));
    });
    // Before block 1 the configured initial key reads.
    for kind in KINDS {
        let f = Fixture::new(kind, 4);
        let dir = tempfile::tempdir().unwrap();
        let app = f.chain(&dir, 0);
        assert_eq!(keys(&app), tower_keys_view(&f.committee, 0, None));
    }
}

/// Before block 1 writes the tower's records, the initial values read.
#[test]
fn status_query_reports_initial_values_before_block_one() {
    for kind in KINDS {
        let f = Fixture::new(kind, 4);
        let dir = tempfile::tempdir().unwrap();
        let app = f.chain(&dir, 0);
        assert!(TowerView::committed(&app.storage)
            .status()
            .unwrap()
            .is_none());
        assert_eq!(
            tower_query(&app, QueryRequest::TowerStatus).unwrap(),
            tower_status_view(&f.committee, 0, None, false)
        );
        assert_eq!(
            tower_query(&app, QueryRequest::TowerCertificate(1)).unwrap(),
            serde_json::Value::Null
        );
    }
}

#[test]
fn certificate_query_returns_stored_bytes() {
    each_kind(4, 11, |f, app| {
        let certificate = f.certificate(1);
        assert_eq!(
            tower_query(app, QueryRequest::TowerCertificate(1)).unwrap(),
            serde_json::Value::Null
        );
        accepted(&commit(app, vec![cert(certificate.clone())])[0]);
        let stored = app.storage.db.get(certificate_key(1)).unwrap().unwrap();
        assert_eq!(stored, certificate.encode());
        assert_eq!(
            tower_query(app, QueryRequest::TowerCertificate(1)).unwrap(),
            serde_json::json!({"encoded_hex": hex::encode(&stored)})
        );
        // Another epoch is not found.
        assert_eq!(
            tower_query(app, QueryRequest::TowerCertificate(2)).unwrap(),
            serde_json::Value::Null
        );
    });
}

#[test]
fn rotation_query_by_key_id() {
    each_kind(4, 11, |f, app| {
        let id = hex::encode(f.next.id());
        assert_eq!(
            tower_query(app, QueryRequest::TowerRotation(&id)).unwrap(),
            serde_json::Value::Null
        );
        let rotation = f.rotation(2);
        accepted(&commit(app, vec![rot(rotation.clone())])[0]);
        assert_eq!(
            tower_query(app, QueryRequest::TowerRotation(&id)).unwrap(),
            serde_json::json!({"encoded_hex": hex::encode(rotation.encode())})
        );
        // The introducing key has no rotation, nor does a made-up id.
        for other in [hex::encode(f.committee.id()), "00".repeat(32)] {
            assert_eq!(
                tower_query(app, QueryRequest::TowerRotation(&other)).unwrap(),
                serde_json::Value::Null
            );
        }
        // A key id is 32 bytes of lowercase hex.
        for bad in [id.to_uppercase(), id[2..].to_string(), String::new()] {
            assert!(tower_query(app, QueryRequest::TowerRotation(&bad)).is_err());
        }
    });
}

#[test]
fn queries_inactive_without_tower() {
    for kind in KINDS {
        let f = Fixture::without_tower(kind);
        let dir = tempfile::tempdir().unwrap();
        let app = f.chain(&dir, 11);
        let id = "ab".repeat(32);
        for request in [
            QueryRequest::TowerStatus,
            QueryRequest::TowerKeys,
            QueryRequest::TowerCertificate(1),
            QueryRequest::TowerRotation(&id),
        ] {
            let error = format!("{:#}", tower_query(&app, request).unwrap_err());
            assert!(error.contains("tower inactive"), "{error}");
        }
    }
}

// Final-review fix wave (Rulings R27–R31).

/// Stage a governance re-anchor to `key` from `effective_epoch` on a copy of
/// the committed state, as its execution would.
fn reanchored(app: &ConsensusApplication, f: &Fixture, key: &Committee, effective_epoch: u64) -> Settlement {
    let mut staged = Settlement::new(app.storage.clone());
    assert_eq!(
        crate::governance_actions::set_committee_key(
            f.config.tower.as_ref(),
            &mut staged,
            &key.public,
            effective_epoch,
        )
        .unwrap(),
        Ok(())
    );
    staged
}
/// Admit `tx` against what `staged` holds over the committed state.
fn admitted_on(
    app: &ConsensusApplication,
    f: &Fixture,
    staged: &Settlement,
    tx: TowerTx,
) -> Result<(), crate::runtime::governance_store::Rule> {
    let height = app.info().unwrap().height;
    let view = TowerView::new(&app.storage, staged);
    admit(f.config.tower.as_ref(), CHAIN, &view, height, &tx, None).unwrap()
}
/// Two certificates for `epoch` by `signer`, for different blocks.
fn conflict_by(signer: &Committee, epoch: u64) -> CertificateConflict {
    CertificateConflict {
        first: signed_certificate(signer, epoch, epoch * E, [1; 32], 2),
        second: signed_certificate(signer, epoch, epoch * E, [9; 32], 2),
    }
}

/// Ruling R27: a conflict is refused while the tower is already frozen,
/// before any signature is counted, so the same evidence cannot be replayed
/// for free and a block full of signature work still fits its budget.
#[test]
fn conflict_while_frozen_refused_before_counting() {
    each_kind(4, 11, |f, app| {
        accepted(&commit(app, vec![conflict(f.conflict(1))])[0]);
        assert!(status(app).frozen);
        rejected(&verdict(app, &conflict(f.conflict(1))), TOWER_FROZEN);
        rejected(&commit(app, vec![conflict(f.conflict(1))])[0], TOWER_FROZEN);
        history_ok(app);
    });
    let mut f = Fixture::new(Kind::Ordinary, 4);
    let limit = 2;
    f.config
        .ordinary
        .as_mut()
        .unwrap()
        .fee_profile
        .max_block_signature_checks = limit;
    let dir = tempfile::tempdir().unwrap();
    let mut app = f.chain(&dir, 11);
    accepted(&commit(&mut app, vec![conflict(f.conflict(1))])[0]);
    let mut block: Vec<Vec<u8>> = (0..limit).map(|i| f.ordinary(&app, 0, i)).collect();
    block.push(conflict(f.conflict(1)));
    assert!(app.process_proposal(input(13, block.clone())).unwrap());
    let results = commit(&mut app, block);
    rejected(&results[limit as usize], TOWER_FROZEN);
}

/// The final review's critical finding: after a governance re-anchor, no key
/// it superseded can freeze the tower again — not the outgoing key, not a key
/// rotated away before it — while the re-anchored key's own conflicts still
/// freeze (Ruling R27).
#[test]
fn reanchor_is_not_undone_by_superseded_keys() {
    each_kind(4, 11, |f, app| {
        // K0 certifies epoch 1, K1 certifies epoch 2, then governance
        // re-anchors to K2 from epoch 3.
        rotate_and_promote(f, app);
        let staged = reanchored(app, f, &f.third, 3);
        for stale in [conflict_by(&f.committee, 1), conflict_by(&f.next, 2)] {
            assert_eq!(
                admitted_on(app, f, &staged, TowerTx::Conflict(stale)),
                Err(crate::runtime::governance_store::Rule(TOWER_NOT_A_CONFLICT))
            );
        }
        assert_eq!(
            admitted_on(app, f, &staged, TowerTx::Conflict(conflict_by(&f.third, 3))),
            Ok(())
        );
    });
}

/// A key that arrived by re-anchor and was later rotated away stays
/// provable for the epochs it certified (Ruling R29).
#[test]
fn reanchored_key_rotated_away_is_still_provable() {
    each_kind(4, 21, |f, app| {
        let fourth = Committee::seeded(10);
        let tower = f.config.tower.as_ref();
        let mut staged = reanchored(app, f, &f.third, 1);
        let mut run = |tx: TowerTx| {
            crate::tower_execution::execute(tower, CHAIN, &mut staged, 22, &tx, None).unwrap()
        };
        assert_eq!(run(TowerTx::Rotation(rotation_to(&f.third, &fourth.public, 2))), Ok(()));
        assert_eq!(run(TowerTx::Certificate(f.certificate_by(&f.third, 1, 2))), Ok(()));
        assert_eq!(run(TowerTx::Certificate(f.certificate_by(&fourth, 2, 2))), Ok(()));
        assert_eq!(
            admitted_on(app, f, &staged, TowerTx::Conflict(conflict_by(&f.third, 1))),
            Ok(())
        );
    });
}

/// Ruling R31: with no tower section, tower bytes are an unsupported
/// transport exactly as before the feature — the same result, gas and
/// application hash as an unknown kind of the same length.
#[test]
fn tower_kinds_without_a_tower_section_are_unsupported_transports() {
    for kind in KINDS {
        let f = Fixture::without_tower(kind);
        let txs = vec![
            cert(f.certificate(1)),
            rot(f.rotation(2)),
            conflict(f.conflict(1)),
        ];
        // The same bytes with the kind's first letter changed.
        let unknown: Vec<Vec<u8>> = txs
            .iter()
            .map(|raw| {
                let mut raw = raw.clone();
                let at = raw.windows(8).position(|w| w == b"\"type\":\"").unwrap() + 8;
                raw[at] = b'x';
                raw
            })
            .collect();
        // Every later step (CheckTx, recheck, both proposal builders, block
        // execution, metering and the activity record) branches on `wire`
        // alone, so the same error means the same path. The application
        // hash also commits to the bytes themselves, so only results compare.
        let dir = tempfile::tempdir().unwrap();
        let mut app = f.chain(&dir, 11);
        for (raw, other) in txs.iter().zip(&unknown) {
            assert_eq!(
                wire(&f.config, raw).unwrap_err().to_string(),
                wire(&f.config, other).unwrap_err().to_string()
            );
            assert_eq!(app.check_tx(raw), app.check_tx(other));
            assert_eq!(
                app.recheck_ordinary_admission(raw),
                app.recheck_ordinary_admission(other)
            );
        }
        assert_eq!(executed(&app, txs.clone()), executed(&app, unknown.clone()));
        assert!(proposed(&app, txs.clone()).is_empty());
        let results = commit(&mut app, txs);
        assert!(results.iter().all(|r| r.code != 0 && r.log != TOWER_INACTIVE));
        let prefix = crate::tower_state::PREFIX.as_bytes();
        assert!(app
            .storage
            .db
            .iterator(IteratorMode::From(prefix, Direction::Forward))
            .next()
            .is_none_or(|item| !item.unwrap().0.starts_with(prefix)));
        history_ok(&app);
    }
}

/// Ruling R30: a chain that activates after genesis starts its initial key at
/// the configured epoch. Its key record, span and floor start there, it
/// certifies from there for `max_key_age_epochs`, and nothing earlier is
/// admitted or provable.
#[test]
fn initial_key_starts_at_its_configured_epoch() {
    for kind in KINDS {
        let mut f = Fixture::new(kind, 2);
        f.config.tower.as_mut().unwrap().initial_effective_epoch = 2;
        let dir = tempfile::tempdir().unwrap();
        // Before block 1, admission reads the configured start too.
        let app = f.chain(&dir, 0);
        let view = TowerView::committed(&app.storage);
        assert_eq!(
            view.span_or_initial(f.config.tower.as_ref().unwrap(), &f.committee.id())
                .unwrap(),
            Some(KeySpan::open(2))
        );
        drop(app);
        let dir = tempfile::tempdir().unwrap();
        let mut app = f.chain(&dir, 41);
        let record = key_record(&app);
        assert_eq!(
            (record.current_effective_epoch, record.floor_epoch),
            (2, 2)
        );
        assert_eq!(span(&app, &f.committee), Some(KeySpan::open(2)));
        rejected(&verdict(&app, &cert(f.certificate(1))), TOWER_KEY);
        rejected(&verdict(&app, &conflict(f.conflict(1))), TOWER_NOT_A_CONFLICT);
        accepted(&commit(&mut app, vec![cert(f.certificate(2))])[0]);
        accepted(&commit(&mut app, vec![cert(f.certificate(3))])[0]);
        rejected(&verdict(&app, &cert(f.certificate(4))), TOWER_KEY_EXPIRED);
        history_ok(&app);
    }
    // The start must leave a representable checkpoint height.
    let mut f = Fixture::new(Kind::Plain, 2);
    f.config.tower.as_mut().unwrap().initial_effective_epoch = u64::MAX / E + 1;
    assert!(f.config.validate().is_err());
    f.config.tower.as_mut().unwrap().initial_effective_epoch = u64::MAX / E;
    f.config.validate().unwrap();
}
