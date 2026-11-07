//! Tower state: the config section, the `consensus:tower:` namespace and the
//! checkpoint hashes (Towers plan 1, Task 3). Mounted under
//! `state_model_tests` for its chain fixtures.
use super::*;
use crate::tower_state::{
    certificate_key, check_entry, checkpoint_key, key_for_epoch, record_checkpoint, rotation_key,
    stage, Entry,
    CommitteeKeyRecord, TowerConfig, TowerStatus, TowerView, KEY_KEY, PREFIX, STATUS_KEY,
};
use dytallix_protocol_types::tower::{CheckpointCertificate, CommitteeRotation};

const KEY_BYTES: usize = 1952;

fn config(epoch_length: u64) -> TowerConfig {
    TowerConfig {
        epoch_length,
        initial_committee_key_hex: hex::encode(vec![7u8; KEY_BYTES]),
        initial_effective_epoch: 0,
        max_key_age_epochs: 4,
    }
}

fn hash(n: u8) -> [u8; 32] {
    [n; 32]
}

fn settlement(dir: &std::path::Path) -> (Arc<Storage>, Settlement) {
    let storage = Arc::new(Storage::open(dir.join("db")).unwrap());
    let staged = Settlement::new(storage.clone());
    (storage, staged)
}

/// Commit a block's staged tower entries, as `commit` does with its writes.
fn commit(storage: &Storage, staged: &Settlement) {
    let mut batch = WriteBatch::default();
    for (key, value) in &staged.tower {
        batch.put(key, value);
    }
    storage.db.write(batch).unwrap();
}

/// The qualification fixture with every key derived from fixed seeds, so its
/// application hash is the same on every run.
fn seeded_inputs() -> Inputs {
    let mut inputs = Inputs::new();
    let (public, _) = ml_dsa_65::KG::keygen_from_seed(&[1u8; 32]);
    let public = public.into_bytes().to_vec();
    let owner = crate::addr::initial_address(
        crate::addr::AddressNetwork::Development,
        CHAIN,
        crate::addr::OriginKeyAlgorithm::MlDsa65,
        &public,
    )
    .unwrap();
    let genesis = String::from_utf8(inputs.genesis.clone())
        .unwrap()
        .replace(&inputs.owner, &owner)
        .into_bytes();
    let (validator, _) = ml_dsa_65::KG::keygen_from_seed(&[2u8; 32]);
    inputs.config.app_state_sha256 = hex::encode(Sha256::digest(&genesis));
    inputs.config.validators[0].pubkey_base64 = B64.encode(validator.into_bytes());
    inputs.genesis = genesis;
    inputs.owner = owner;
    inputs.public = public;
    inputs.secret = Vec::new();
    inputs
}

/// Application hash and state digest of the seeded fixture at height 4,
/// recorded from the base commit 1567157, before any tower code existed.
const BASE_APP_HASH: &str = "84fa39dd98f9cb3f7f2f7c036054175bfe8ee0f5cdad59411947794153b96c8b";
const BASE_STATE_DIGEST: &str = "e8358186f32249f7dc6e55b36b0807458ac66a81dec3e7a481dc150e54b4e17e";

#[test]
fn no_tower_section_changes_nothing() {
    let inputs = seeded_inputs();
    let dir = tempfile::tempdir().unwrap();
    let app = committed_chain(&inputs, &dir.path().join("db"), 4);
    let info = app.info().unwrap();
    let head = read_head(&app.storage).unwrap().unwrap();
    assert_eq!(info.app_hash, BASE_APP_HASH);
    assert_eq!(head.state_digest, BASE_STATE_DIGEST);
}

#[test]
fn config_validation() {
    config(10).validate().unwrap();
    config(2).validate().unwrap();
    // epoch_length below 2.
    for epoch_length in [0, 1] {
        assert!(config(epoch_length).validate().is_err());
    }
    // A key that is not 1,952 bytes, or not hexadecimal.
    for key in [
        hex::encode(vec![7u8; KEY_BYTES - 1]),
        hex::encode(vec![7u8; KEY_BYTES + 1]),
        String::new(),
        "zz".repeat(KEY_BYTES),
    ] {
        let mut bad = config(10);
        bad.initial_committee_key_hex = key;
        assert!(bad.validate().is_err());
    }
    // max_key_age_epochs below 1.
    let mut bad = config(10);
    bad.max_key_age_epochs = 0;
    assert!(bad.validate().is_err());
}

#[test]
fn records_only_multiples_of_epoch() {
    let dir = tempfile::tempdir().unwrap();
    let (storage, mut staged) = settlement(dir.path());
    let config = config(10);
    for (height, n) in [(9, 9), (10, 10), (11, 11), (20, 20)] {
        record_checkpoint(&mut staged, &config, height, hash(n)).unwrap();
    }
    let view = TowerView::new(&storage, &staged);
    for (height, expected) in [
        (9, None),
        (10, Some(hash(10))),
        (11, None),
        (20, Some(hash(20))),
    ] {
        assert_eq!(view.checkpoint_hash(height).unwrap(), expected);
    }
    let checkpoints: Vec<_> = staged
        .tower
        .keys()
        .filter(|key| key.starts_with(b"consensus:tower:v1:checkpoint:"))
        .cloned()
        .collect();
    assert_eq!(
        checkpoints,
        [
            checkpoint_key(10).into_bytes(),
            checkpoint_key(20).into_bytes()
        ]
    );
    // A height is recorded once.
    assert!(record_checkpoint(&mut staged, &config, 10, hash(1)).is_err());
}

#[test]
fn initialises_status_and_key_once() {
    let dir = tempfile::tempdir().unwrap();
    let (storage, mut first) = settlement(dir.path());
    let config = config(10);
    record_checkpoint(&mut first, &config, 1, hash(1)).unwrap();
    assert!(first.tower.contains_key(STATUS_KEY.as_bytes()));
    assert!(first.tower.contains_key(KEY_KEY.as_bytes()));
    commit(&storage, &first);

    let mut second = Settlement::new(storage.clone());
    record_checkpoint(&mut second, &config, 2, hash(2)).unwrap();
    assert!(second.tower.is_empty(), "block 2 rewrites nothing");

    let view = TowerView::committed(&storage);
    assert_eq!(
        view.status().unwrap().unwrap(),
        TowerStatus {
            schema: 1,
            certified_height: 0,
            last_certified_epoch: None,
            frozen: false,
        }
    );
    let record = view.key_record().unwrap().unwrap();
    assert_eq!(record.current, config.initial_key().unwrap());
    assert_eq!((record.current_effective_epoch, record.pending), (0, None));
}

#[test]
fn key_for_epoch_switches_at_pending() {
    let mut record = CommitteeKeyRecord::initial(&config(10)).unwrap();
    let pending = vec![9u8; KEY_BYTES];
    assert_eq!(key_for_epoch(&record, 0), &record.current[..]);
    assert_eq!(key_for_epoch(&record, u64::MAX), &record.current[..]);
    record.pending = Some((pending.clone(), 5));
    assert_eq!(key_for_epoch(&record, 4), &record.current[..]);
    assert_eq!(key_for_epoch(&record, 5), &pending[..]);
    assert_eq!(key_for_epoch(&record, 6), &pending[..]);
}

#[test]
fn records_are_canonical_and_bounded() {
    let status = TowerStatus {
        schema: 1,
        certified_height: 30,
        last_certified_epoch: Some(3),
        frozen: true,
    };
    assert_eq!(
        TowerStatus::decode(&status.encode().unwrap()).unwrap(),
        status
    );
    assert!(TowerStatus::decode(br#"{"schema":1,"certified_height":0,"frozen":false}"#).is_err());
    assert!(TowerStatus::decode(
        br#"{"schema":2,"certified_height":0,"last_certified_epoch":null,"frozen":false}"#
    )
    .is_err());
    assert!(TowerStatus::decode(
        br#"{"schema":1, "certified_height":0,"last_certified_epoch":null,"frozen":false}"#
    )
    .is_err());

    let mut record = CommitteeKeyRecord::initial(&config(10)).unwrap();
    record.pending = Some((vec![9u8; KEY_BYTES], 5));
    let bytes = record.encode().unwrap();
    assert_eq!(CommitteeKeyRecord::decode(&bytes).unwrap(), record);
    // Upper-case hex decodes but is not what encoding writes.
    let upper = String::from_utf8(bytes.clone())
        .unwrap()
        .replace("09", "0A");
    assert!(CommitteeKeyRecord::decode(upper.as_bytes()).is_err());
    let mut short = record.clone();
    short.current.pop();
    assert!(short.encode().is_err());
    short = record.clone();
    short.pending = Some((vec![9u8; 3], 5));
    assert!(short.encode().is_err());
    short = record.clone();
    short.schema = 2;
    assert!(short.encode().is_err());
    assert!(CommitteeKeyRecord::decode(&vec![b' '; 70_000]).is_err());
}

#[test]
fn view_reads_staged_over_stored_and_is_independent_of_the_settlement() {
    let dir = tempfile::tempdir().unwrap();
    let (storage, mut staged) = settlement(dir.path());
    let config = config(10);
    record_checkpoint(&mut staged, &config, 10, hash(10)).unwrap();
    commit(&storage, &staged);

    let mut next = Settlement::new(storage.clone());
    let frozen = TowerStatus {
        frozen: true,
        ..TowerStatus::initial()
    };
    crate::tower_state::stage_status(&mut next, &frozen).unwrap();
    // The view holds no borrow of the settlement, so it is held while the
    // settlement is written (`apply(staged: &mut Settlement, view: &TowerView, ..)`).
    let view = TowerView::new(&storage, &next);
    stage(&mut next, &checkpoint_key(20), hash(20).to_vec());
    assert_eq!(view.status().unwrap().unwrap(), frozen);
    assert_eq!(view.checkpoint_hash(10).unwrap(), Some(hash(10)));
    assert_eq!(
        view.checkpoint_hash(20).unwrap(),
        None,
        "taken before the write"
    );
    assert_eq!(
        TowerView::new(&storage, &next).checkpoint_hash(20).unwrap(),
        Some(hash(20))
    );
    // Stored state alone shows the committed status.
    assert_eq!(
        TowerView::committed(&storage).status().unwrap().unwrap(),
        TowerStatus::initial()
    );
    assert!(view.certificate(1).unwrap().is_none());
    assert!(view.rotation(&[1; 32]).unwrap().is_none());
}

#[test]
fn staged_entries_become_block_writes_without_collisions() {
    let dir = tempfile::tempdir().unwrap();
    let (_storage, mut staged) = settlement(dir.path());
    record_checkpoint(&mut staged, &config(2), 2, hash(2)).unwrap();
    let writes = staged.writes().unwrap();
    assert_eq!(
        writes
            .keys()
            .filter(|key| key.starts_with(PREFIX.as_bytes()))
            .count(),
        // Status, key, the initial key's span (Ruling R12) and checkpoint.
        4
    );
    // A tower entry that collides with a lifecycle write is refused.
    staged
        .lifecycle
        .insert(STATUS_KEY.as_bytes().to_vec(), vec![1]);
    assert!(staged.writes().is_err());
}

#[test]
fn every_tower_key_is_in_the_state_commitment() {
    assert!(STATE_PREFIXES.contains(&PREFIX.as_bytes()));
    assert_eq!(STATE_PREFIXES.len(), 20);
    for key in [
        STATUS_KEY.to_string(),
        KEY_KEY.to_string(),
        checkpoint_key(10),
        checkpoint_key(u64::MAX),
        certificate_key(1),
        rotation_key(&[0xab; 32]),
    ] {
        assert!(key.starts_with(PREFIX), "{key}");
        assert!(selected(key.as_bytes(), false), "{key}");
    }
    assert_eq!(
        checkpoint_key(10),
        "consensus:tower:v1:checkpoint:00000000000000000010"
    );
    assert_eq!(
        certificate_key(3),
        "consensus:tower:v1:certificate:00000000000000000003"
    );
    assert_eq!(
        rotation_key(&[0xab; 32]),
        format!("consensus:tower:v1:rotation:{}", "ab".repeat(32))
    );
}

/// The `tower` section is optional: absent, the configuration's bytes are
/// what they were, and the stored configuration still matches byte for byte.
#[test]
fn tower_section_is_optional_explicit_and_validated() {
    let inputs = seeded_inputs();
    let off = serde_json::to_vec(&inputs.config).unwrap();
    let mut value: serde_json::Value = serde_json::from_slice(&off).unwrap();
    assert!(value.get("tower").is_none());
    assert_eq!(
        serde_json::to_vec(&serde_json::from_slice::<ConsensusConfig>(&off).unwrap()).unwrap(),
        off
    );
    value["tower"] = serde_json::Value::Null;
    assert!(serde_json::from_value::<ConsensusConfig>(value.clone()).is_err());
    value["tower"] = serde_json::json!({"epoch_length": 10, "max_key_age_epochs": 4,
        "initial_committee_key_hex": hex::encode(vec![7u8; KEY_BYTES]), "extra": 1});
    assert!(serde_json::from_value::<ConsensusConfig>(value).is_err());

    let mut on = inputs.config.clone();
    on.validate().unwrap();
    on.tower = Some(config(10));
    on.validate().unwrap();
    let bytes = serde_json::to_vec(&on).unwrap();
    assert_eq!(
        serde_json::to_vec(&serde_json::from_slice::<ConsensusConfig>(&bytes).unwrap()).unwrap(),
        bytes
    );
    assert_ne!(bytes, off);
    for epoch_length in [0, 1] {
        on.tower = Some(config(epoch_length));
        assert!(on.validate().is_err());
    }
}

/// A chain without the section writes no tower key, and a stray one is
/// refused.
#[test]
fn no_tower_section_writes_no_tower_state_and_refuses_a_stray_key() {
    let inputs = seeded_inputs();
    let dir = tempfile::tempdir().unwrap();
    let mut app = committed_chain(&inputs, &dir.path().join("db"), 12);
    assert!(app
        .storage
        .db
        .iterator(IteratorMode::From(
            PREFIX.as_bytes(),
            rocksdb::Direction::Forward
        ))
        .next()
        .is_none_or(|item| !item.unwrap().0.starts_with(PREFIX.as_bytes())));
    app.info().unwrap();
    app.storage.db.put(STATUS_KEY, b"{}").unwrap();
    // The state tree check meets it first; either refusal stops the chain.
    assert!(app.info().is_err());
    // The complete history check alone, with no tower section configured.
    let error = history_error(&app).unwrap();
    assert!(error.contains("unconfigured tower state"), "{error}");
}

fn tower_inputs(epoch_length: u64) -> Inputs {
    let mut inputs = seeded_inputs();
    inputs.config.tower = Some(config(epoch_length));
    inputs
}

fn block_hash(height: u64) -> [u8; 32] {
    hex::decode(block(height, vec![]).hash)
        .unwrap()
        .try_into()
        .unwrap()
}

/// A chain with the section commits the status, the key and each checkpoint
/// in the state commitment, and passes the complete check.
#[test]
fn tower_chain_commits_checkpoints() {
    let inputs = tower_inputs(10);
    let dir = tempfile::tempdir().unwrap();
    let app = committed_chain(&inputs, &dir.path().join("db"), 12);
    let view = TowerView::committed(&app.storage);
    for height in 1..=12 {
        let expected = (height % 10 == 0).then(|| block_hash(height));
        assert_eq!(view.checkpoint_hash(height).unwrap(), expected, "{height}");
    }
    assert_eq!(view.status().unwrap().unwrap(), TowerStatus::initial());
    assert_eq!(
        view.key_record().unwrap().unwrap(),
        CommitteeKeyRecord::initial(&config(10)).unwrap()
    );
    let head = read_head(&app.storage).unwrap().unwrap();
    assert_eq!(
        head.state_digest,
        reference_state_digest(&app.storage, &Writes::new(), false).unwrap()
    );
    assert_eq!(
        head.state_digest,
        full_scan_state_digest(&app.storage, &Writes::new(), false)
    );
    app.info().unwrap();
    // The state digest binds the checkpoint: without it the digest differs.
    let mut without = Writes::new();
    without.insert(checkpoint_key(10).into_bytes(), vec![0; 32]);
    assert_ne!(
        reference_state_digest(&app.storage, &without, false).unwrap(),
        head.state_digest
    );
}

/// Review Focus 1: a checkpoint recorded at 10 is in the snapshot of height
/// 12, restores on an empty node under the trusted application hash, and is
/// still there after the restored node restarts and passes its startup check.
#[test]
fn checkpoint_survives_snapshot_restore() {
    use crate::snapshot::decode_entries;
    let inputs = tower_inputs(10);
    let dir = tempfile::tempdir().unwrap();
    let (mut source, raw, chunks) = snapshotted_chain(&inputs, &dir.path().join("source"));
    let entries = decode_entries(&chunks.concat()).unwrap();
    assert!(entries
        .iter()
        .any(|(key, value)| key == checkpoint_key(10).as_bytes() && value == &block_hash(10)));
    let trusted = source.info().unwrap().app_hash;
    let target_path = dir.path().join("target");
    let mut target = inputs.open(&target_path);
    assert_eq!(
        offer(&mut target, &raw, chunks.len(), &trusted),
        SnapshotOffer::Accept
    );
    for (index, chunk) in chunks.iter().enumerate() {
        assert_eq!(
            target
                .apply_snapshot_chunk(u32::try_from(index).unwrap(), chunk)
                .unwrap(),
            SnapshotChunk::Accept
        );
    }
    assert_eq!(target.info().unwrap(), source.info().unwrap());
    assert_eq!(
        TowerView::committed(&target.storage)
            .checkpoint_hash(10)
            .unwrap(),
        Some(block_hash(10))
    );
    drop(target);
    let mut target = inputs.open(&target_path);
    verify_recovery(&target.storage).unwrap();
    let view = TowerView::committed(&target.storage);
    assert_eq!(view.checkpoint_hash(10).unwrap(), Some(block_hash(10)));
    assert_eq!(view.status().unwrap().unwrap(), TowerStatus::initial());
    for height in 13..=16 {
        commit_next(&mut source, height);
        commit_next(&mut target, height);
        assert_eq!(target.info().unwrap(), source.info().unwrap());
    }
}

/// The complete history check on its own: it does not read the state tree,
/// so a tampered entry meets this check and not the commitment check.
fn history_error(app: &ConsensusApplication) -> Option<String> {
    verify_recovery_with(&HistoryRead::new(&app.storage))
        .err()
        .map(|e| format!("{e:#}"))
}

/// Only the tower's part of the complete check, for entries the state
/// commitment would refuse first.
fn tower_check(app: &ConsensusApplication) -> Option<String> {
    let head = block_lifecycle::height(&app.storage, "meta:height").unwrap();
    verify_tower_state(&HistoryRead::new(&app.storage), &app.config, head)
        .err()
        .map(|e| format!("{e:#}"))
}

fn tower_app(dir: &std::path::Path, height: u64) -> ConsensusApplication {
    committed_chain(&tower_inputs(10), &dir.join("db"), height)
}

fn put(app: &ConsensusApplication, key: &str, value: &[u8]) {
    app.storage.db.put(key, value).unwrap();
}

fn certificate() -> Vec<u8> {
    CheckpointCertificate {
        version: 1,
        epoch: 1,
        height: 10,
        block_hash: [1; 32],
        digest: [2; 32],
        key_id: [3; 32],
        signature: vec![4; 3309],
    }
    .encode()
}

fn rotation() -> Vec<u8> {
    CommitteeRotation {
        version: 1,
        effective_epoch: 3,
        new_key: vec![5; KEY_BYTES],
        signer_key_id: [6; 32],
        signature: vec![7; 3309],
    }
    .encode()
}

#[test]
fn history_check_accepts_what_the_tower_writes() {
    let dir = tempfile::tempdir().unwrap();
    let app = tower_app(dir.path(), 12);
    assert_eq!(history_error(&app), None);
    assert_eq!(tower_check(&app), None);
    // Certificates and rotations have no writer yet; their keys and values
    // are accepted in the one shape the key functions give them.
    put(&app, &certificate_key(1), &certificate());
    put(&app, &rotation_key(&[9; 32]), &rotation());
    assert_eq!(tower_check(&app), None);
}

#[test]
fn history_check_refuses_a_checkpoint_at_a_non_multiple_height() {
    let dir = tempfile::tempdir().unwrap();
    let app = tower_app(dir.path(), 12);
    put(&app, &checkpoint_key(11), &block_hash(11));
    let error = history_error(&app).unwrap();
    assert!(error.contains("multiple of the epoch length"), "{error}");
}

#[test]
fn history_check_refuses_a_checkpoint_that_differs_from_its_block() {
    let dir = tempfile::tempdir().unwrap();
    let app = tower_app(dir.path(), 12);
    put(&app, &checkpoint_key(10), &[0; 32]);
    let error = history_error(&app).unwrap();
    assert!(error.contains("differs from its block"), "{error}");
}

#[test]
fn history_check_refuses_a_checkpoint_above_the_head() {
    let dir = tempfile::tempdir().unwrap();
    let app = tower_app(dir.path(), 12);
    put(&app, &checkpoint_key(20), &[0; 32]);
    let error = history_error(&app).unwrap();
    assert!(error.contains("above the committed head"), "{error}");
    // A checkpoint at height zero has no block either.
    let dir = tempfile::tempdir().unwrap();
    let app = tower_app(dir.path(), 12);
    put(&app, &checkpoint_key(0), &[0; 32]);
    assert!(history_error(&app)
        .unwrap()
        .contains("multiple of the epoch length"));
}

#[test]
fn history_check_refuses_an_undecodable_record() {
    for (key, value) in [
        (STATUS_KEY, b"{}".to_vec()),
        (
            STATUS_KEY,
            br#"{"schema":2,"certified_height":0,"last_certified_epoch":null,"frozen":false}"#
                .to_vec(),
        ),
        (KEY_KEY, b"junk".to_vec()),
        (checkpoint_key(10).leak() as &str, vec![1; 31]),
        (certificate_key(1).leak() as &str, vec![0; 3421]),
        (rotation_key(&[9; 32]).leak() as &str, vec![0; 5302]),
    ] {
        let dir = tempfile::tempdir().unwrap();
        let app = tower_app(dir.path(), 12);
        put(&app, key, &value);
        let error = history_error(&app).unwrap_or_default();
        assert!(
            error.contains("Tower") || error.contains("tower"),
            "{key}: {error}"
        );
    }
}

#[test]
fn history_check_refuses_an_unknown_key_shape() {
    for key in [
        "consensus:tower:v1:junk".to_string(),
        "consensus:tower:v2:status".to_string(),
        "consensus:tower:v1:status:extra".to_string(),
        "consensus:tower:v1:checkpoint:10".to_string(),
        format!("{}x", checkpoint_key(10)),
        "consensus:tower:v1:certificate:1".to_string(),
        format!("consensus:tower:v1:rotation:{}", "AB".repeat(32)),
        format!("consensus:tower:v1:rotation:{}", "ab".repeat(31)),
        "consensus:tower:".to_string(),
    ] {
        let dir = tempfile::tempdir().unwrap();
        let app = tower_app(dir.path(), 12);
        let value = if key.contains("rotation") {
            rotation()
        } else {
            certificate()
        };
        put(&app, &key, &value);
        let error = history_error(&app).unwrap_or_default();
        assert!(
            error.contains("Tower") || error.contains("tower"),
            "{key}: {error}"
        );
    }
}

/// Window mode prunes block records: a checkpoint is compared with its block
/// where the record is held, and a pruned one keeps the height checks only.
#[test]
fn history_check_compares_checkpoints_with_the_blocks_still_held() {
    let dir = tempfile::tempdir().unwrap();
    let app = tower_app(dir.path(), 40);
    assert_eq!(retained_from(&app.storage).unwrap(), 37);
    assert!(app.storage.db.get(record_key(10)).unwrap().is_none());
    assert!(app.storage.db.get(record_key(40)).unwrap().is_some());
    assert_eq!(history_error(&app), None);
    assert_eq!(tower_check(&app), None);
    // Heights 10, 20 and 30 are pruned: their hashes cannot be compared.
    put(&app, &checkpoint_key(10), &[0; 32]);
    assert_eq!(tower_check(&app), None);
    // The height rules still bind a pruned height, and a held block binds.
    put(&app, &checkpoint_key(11), &[0; 32]);
    assert!(tower_check(&app)
        .unwrap()
        .contains("multiple of the epoch length"));
    app.storage.db.delete(checkpoint_key(11)).unwrap();
    put(&app, &checkpoint_key(40), &[0; 32]);
    assert!(tower_check(&app)
        .unwrap()
        .contains("differs from its block"));
    assert!(history_error(&app)
        .unwrap()
        .contains("differs from its block"));
}

/// Ruling R29: an anchor record is the key its id names, 1,952 bytes.
#[test]
fn check_entry_accepts_only_the_key_an_anchor_id_names() {
    let tower = config(10);
    let key = vec![5u8; KEY_BYTES];
    let id = dytallix_protocol_types::tower::key_id(&key);
    let entry = crate::tower_state::anchor_key(&id);
    assert_eq!(
        check_entry(&tower, entry.as_bytes(), &key).unwrap(),
        Entry::Anchor
    );
    let other = vec![6u8; KEY_BYTES];
    assert!(check_entry(&tower, entry.as_bytes(), &other).is_err());
    assert!(check_entry(&tower, entry.as_bytes(), &key[1..]).is_err());
    let upper = entry.to_uppercase().replace("CONSENSUS:TOWER:V1:ANCHOR:", "consensus:tower:v1:anchor:");
    assert!(check_entry(&tower, upper.as_bytes(), &key).is_err());
}

/// Ruling R27: the floor never passes the current key's first epoch, and the
/// initial record starts both at the configured epoch (Ruling R30).
#[test]
fn key_record_floor_is_bounded_by_the_current_key() {
    let mut tower = config(10);
    tower.initial_effective_epoch = 7;
    let mut record = CommitteeKeyRecord::initial(&tower).unwrap();
    assert_eq!((record.current_effective_epoch, record.floor_epoch), (7, 7));
    record.floor_epoch = 8;
    assert!(record.encode().is_err());
    record.floor_epoch = 0;
    let raw = record.encode().unwrap();
    assert_eq!(CommitteeKeyRecord::decode(&raw).unwrap(), record);
}

/// The record in protocol-types' state-proof vector, which Go's light client
/// decodes, is one the chain itself decodes and writes byte for byte (Ruling
/// R35).
#[test]
fn state_proof_vector_record_is_the_chains_encoding() {
    use base64::Engine as _;
    let path = std::path::PathBuf::from(env!("CARGO_MANIFEST_DIR"))
        .join("../../crates/protocol-types/testdata/state_proof_vector.json");
    let file: serde_json::Value =
        serde_json::from_str(&std::fs::read_to_string(path).unwrap()).unwrap();
    let view: serde_json::Value = serde_json::from_slice(
        &hex::decode(file["view_json_hex"].as_str().unwrap()).unwrap(),
    )
    .unwrap();
    let value = base64::engine::general_purpose::STANDARD
        .decode(view["value"].as_str().unwrap())
        .unwrap();
    let record = CommitteeKeyRecord::decode(&value).unwrap();
    assert_eq!(
        (
            record.current_effective_epoch,
            record.floor_epoch,
            record.pending.as_ref().map(|(_, epoch)| *epoch)
        ),
        (5, 4, Some(9))
    );
    assert_eq!(record.encode().unwrap(), value);
}
