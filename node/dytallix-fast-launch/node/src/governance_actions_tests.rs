use super::*;
use crate::runtime::governance_candidate::{tests::example, ActionClassLimit, Bounds};
use crate::storage::state::Storage;
use crate::tower_state::{
    record_checkpoint, span_key, stage_key_record, stage_status, CommitteeKeyRecord, KeySpan,
    TowerConfig, TowerStatus, KEY_KEY, STATUS_KEY,
};
use dytallix_protocol_types::tower::{key_id, PUBLIC_KEY_BYTES};
use std::sync::Arc;

fn fees(candidate: &GovernanceCandidateConfig) -> FeeValues {
    let base = &candidate.fee_profile.base;
    FeeValues {
        gas_price: base.gas_price,
        transaction_overhead: base.transaction_overhead,
        receipt_metadata_cost: base.receipt_metadata_cost,
        wire_byte_cost: base.wire_byte_cost,
        read_byte_cost: base.read_byte_cost,
        write_byte_cost: base.write_byte_cost,
        action_costs: base.action_costs,
        signature_costs: base.signature_costs.clone(),
        validator_proof_costs: base.validator_proof_costs.clone(),
        governance_action_costs: candidate.fee_profile.governance_action_costs,
        account_creation_fee_udrt: base.account_creation_fee_udrt,
    }
}
fn check(candidate: &GovernanceCandidateConfig, change: &ParameterChange) -> Result<(), Rule> {
    validate_proposal(candidate, CLASS_PARAMETER_CHANGE, &encode(change).unwrap())
}

#[test]
fn proposals_need_an_enabled_class_canonical_bytes_and_genesis_bounds() {
    let mut candidate = example();
    // A fee change carries every cost, so it needs a larger class bound.
    candidate.action_classes[0].max_data_bytes = 1_000;
    assert_eq!(
        check(&candidate, &ParameterChange::MinSelfBond(1_000)),
        Ok(())
    );
    assert_eq!(
        check(&candidate, &ParameterChange::MinSelfBond(1_001)),
        Err(Rule("GOVERNANCE_PARAMETER_OUT_OF_BOUNDS"))
    );
    assert_eq!(
        check(&candidate, &ParameterChange::MaxActive(0)),
        Err(Rule("GOVERNANCE_PARAMETER_OUT_OF_BOUNDS"))
    );
    assert_eq!(
        check(&candidate, &ParameterChange::Fees(fees(&candidate))),
        Ok(())
    );
    for mutate in [
        |v: &mut FeeValues| v.gas_price = 11,
        |v: &mut FeeValues| v.write_byte_cost = 101,
        |v: &mut FeeValues| v.governance_action_costs[1] = 0,
        |v: &mut FeeValues| v.account_creation_fee_udrt = 10_001,
    ] {
        let mut values = fees(&candidate);
        mutate(&mut values);
        assert_eq!(
            check(&candidate, &ParameterChange::Fees(values)),
            Err(Rule("GOVERNANCE_PARAMETER_OUT_OF_BOUNDS"))
        );
    }
    let mut bytes = encode(&ParameterChange::MaxActive(3)).unwrap();
    bytes.push(0);
    assert_eq!(
        validate_proposal(&candidate, CLASS_PARAMETER_CHANGE, &bytes),
        Err(Rule("GOVERNANCE_ACTION_MALFORMED"))
    );
    // The registry class is not enabled in this candidate.
    let add = encode(&RegistryChange::Add {
        validator_id: "v".into(),
        owner: "o".into(),
    })
    .unwrap();
    assert_eq!(
        validate_proposal(&candidate, CLASS_VALIDATOR_REGISTRY, &add),
        Err(Rule("GOVERNANCE_CLASS_NOT_ENABLED"))
    );
    let mut small = candidate.clone();
    small.action_classes[0].max_data_bytes = 2;
    assert_eq!(
        check(&small, &ParameterChange::MaxActive(3)),
        Err(Rule("GOVERNANCE_ACTION_TOO_LARGE"))
    );
}

/// The approved profile shape (P01, 30 September 2026) at `gas_price`:
/// floor pricing, so the reference basic Send pays the minimum gas.
fn approved(candidate: &mut GovernanceCandidateConfig, gas_price: u64) -> FeeValues {
    candidate.action_classes[0].max_data_bytes = 1_000;
    candidate.fee_profile.base.minimum_gas = 100_000;
    candidate.parameter_bounds.gas_price = Bounds { min: 1, max: 1_000 };
    candidate.parameter_bounds.resource_cost = Bounds { min: 0, max: 100_000 };
    candidate.parameter_bounds.reference_send_fee_udrt = Bounds {
        min: 100_000,
        max: 10_000_000,
    };
    let mut values = fees(candidate);
    values.gas_price = gas_price;
    values.transaction_overhead = 10_000;
    values.receipt_metadata_cost = 1_000;
    values.wire_byte_cost = 2;
    values.read_byte_cost = 0;
    values.write_byte_cost = 1;
    values.action_costs = [5_000; 12];
    values.signature_costs.insert("mldsa65".into(), 20_000);
    values
}

#[test]
fn a_fee_change_keeps_the_reference_send_inside_its_genesis_bound() {
    let mut candidate = example();
    // 47,616 gas pays the 100,000 floor: 1 DRT at price 10, the approved
    // range's ends at prices 1 and 100.
    for (price, fee) in [(1, 100_000), (10, 1_000_000), (100, 10_000_000)] {
        let values = approved(&mut candidate, price);
        assert_eq!(reference_send_fee(&values, 100_000), Some(fee));
        assert_eq!(check(&candidate, &ParameterChange::Fees(values)), Ok(()), "{price}");
    }
    let out = Err(Rule("GOVERNANCE_REFERENCE_SEND_FEE_OUT_OF_BOUNDS"));
    let above = approved(&mut candidate, 101);
    assert_eq!(check(&candidate, &ParameterChange::Fees(above)), out);
    // Per-byte costs move it too, though each stays inside its own bound:
    // reads at 1,000 a byte add 5,536,000 gas, about 55.8 DRT at price 10;
    // at 100 a byte the Send costs about 6.01 DRT.
    let mut values = approved(&mut candidate, 10);
    values.read_byte_cost = 1_000;
    assert_eq!(reference_send_fee(&values, 100_000), Some((5_536_000 + 47_616) * 10));
    assert_eq!(check(&candidate, &ParameterChange::Fees(values.clone())), out);
    values.read_byte_cost = 100;
    assert_eq!(reference_send_fee(&values, 100_000), Some((553_600 + 47_616) * 10));
    assert_eq!(check(&candidate, &ParameterChange::Fees(values)), Ok(()));
    // Under the floor, the minimum gas sets the fee; a profile without the
    // ML-DSA-65 price cannot be priced and is refused.
    let mut values = approved(&mut candidate, 10);
    values.wire_byte_cost = 0;
    assert_eq!(reference_send_fee(&values, 100_000), Some(1_000_000));
    values.signature_costs.clear();
    values.signature_costs.insert("mldsa87".into(), 20_000);
    assert_eq!(reference_send_fee(&values, 100_000), None);
    assert_eq!(check(&candidate, &ParameterChange::Fees(values)), out);
    // The bound itself is a genesis value with a floor of 1 uDRT.
    candidate.parameter_bounds.reference_send_fee_udrt = Bounds { min: 0, max: 1 };
    assert!(candidate.parameter_bounds.validate().is_err());
    candidate.parameter_bounds.reference_send_fee_udrt = Bounds { min: 5, max: 4 };
    assert!(candidate.parameter_bounds.validate().is_err());
}

#[test]
fn a_fee_change_keeps_every_ungoverned_profile_field() {
    let candidate = example();
    let base = &candidate.fee_profile.base;
    let mut values = fees(&candidate);
    values.gas_price = 5;
    values.account_creation_fee_udrt = 7;
    let next = with_fees(base, &values, 40).unwrap();
    assert_eq!(
        (next.version, next.activation_height),
        (base.version + 1, 40)
    );
    assert_eq!((next.gas_price, next.account_creation_fee_udrt), (5, 7));
    let mut same = next.clone();
    same.version = base.version;
    same.activation_height = base.activation_height;
    same.gas_price = base.gas_price;
    same.account_creation_fee_udrt = base.account_creation_fee_udrt;
    assert_eq!(&same, base);
    values.signature_costs.insert("mldsa87".into(), 1);
    assert_eq!(
        with_fees(base, &values, 40),
        Err(Rule("GOVERNANCE_FEE_ALGORITHMS_DIFFER"))
    );
}

/// Clients build action data with the protocol-types encoder (clients v1);
/// it must equal the chain's bincode bytes and decode back canonically.
#[test]
fn client_action_data_matches_the_chain_encoding() {
    use dytallix_protocol_types::governance_action as client;
    assert_eq!(client::CLASS_PARAMETER_CHANGE, CLASS_PARAMETER_CHANGE);
    assert_eq!(client::CLASS_VALIDATOR_REGISTRY, CLASS_VALIDATOR_REGISTRY);
    assert_eq!(client::CLASS_COMMITTEE, CLASS_COMMITTEE);
    let mut values = fees(&example());
    values.signature_costs.insert("mldsa87".into(), 9);
    values.validator_proof_costs.insert("zeta-é".into(), u64::MAX);
    values.account_creation_fee_udrt = u128::MAX - 7;
    let parameters = [
        ParameterChange::Fees(values),
        ParameterChange::MinSelfBond(u128::MAX),
        ParameterChange::MaxActive(16),
    ];
    for change in parameters {
        let data = change.action_data();
        assert_eq!(data, encode(&change).unwrap(), "{change:?}");
        assert_eq!(decode::<ParameterChange>(&data), Ok(change));
    }
    let registry = [
        RegistryChange::Add {
            validator_id: "validator-é".into(),
            owner: "dyt1owner".into(),
        },
        RegistryChange::Remove {
            validator_id: String::new(),
        },
    ];
    for change in registry {
        let data = change.action_data();
        assert_eq!(data, encode(&change).unwrap(), "{change:?}");
        assert_eq!(decode::<RegistryChange>(&data), Ok(change));
    }
}

// ---- class 3: committee re-anchor (Towers plan 1, Task 5) ----

const FEES_HEX: &str = "000000000200000000000000030000000000000004000000000000000500000000000000060000000000000007000000000000000100000000000000020000000000000003000000000000000400000000000000050000000000000006000000000000000700000000000000080000000000000009000000000000000a000000000000000b000000000000000c00000000000000010000000000000007000000000000006d6c64736136350900000000000000010000000000000007000000000000006d6c64736136350a000000000000000d000000000000000e000000000000000f00000000000000e8030000000000000000000000000000";

fn unhex(text: &str) -> Vec<u8> {
    hex::decode(text).unwrap()
}

/// Classes 1 and 2 decode from the bytes captured before class 3 existed and
/// encode back to them exactly.
#[test]
fn existing_governance_encodings_unchanged() {
    let fees = FeeValues {
        gas_price: 2,
        transaction_overhead: 3,
        receipt_metadata_cost: 4,
        wire_byte_cost: 5,
        read_byte_cost: 6,
        write_byte_cost: 7,
        action_costs: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12],
        signature_costs: [("mldsa65".to_string(), 9)].into(),
        validator_proof_costs: [("mldsa65".to_string(), 10)].into(),
        governance_action_costs: [13, 14, 15],
        account_creation_fee_udrt: 1000,
    };
    for (change, bytes) in [
        (ParameterChange::Fees(fees), unhex(FEES_HEX)),
        (
            ParameterChange::MinSelfBond(1),
            unhex("0100000001000000000000000000000000000000"),
        ),
        (ParameterChange::MaxActive(16), unhex("020000001000000000000000")),
    ] {
        assert_eq!(decode::<ParameterChange>(&bytes), Ok(change.clone()));
        assert_eq!(encode(&change).unwrap(), bytes, "{change:?}");
    }
    for (change, bytes) in [
        (
            RegistryChange::Add {
                validator_id: "v1".into(),
                owner: "o".into(),
            },
            unhex("000000000200000000000000763101000000000000006f"),
        ),
        (
            RegistryChange::Remove {
                validator_id: "v1".into(),
            },
            unhex("0100000002000000000000007631"),
        ),
    ] {
        assert_eq!(decode::<RegistryChange>(&bytes), Ok(change.clone()));
        assert_eq!(encode(&change).unwrap(), bytes, "{change:?}");
    }
}

#[test]
fn committee_change_matches_the_client_encoding() {
    let change = CommitteeChange::SetCommitteeKey {
        public_key: key(3),
        effective_epoch: u64::MAX - 1,
    };
    let data = change.action_data();
    assert_eq!(data.len(), 4 + 8 + PUBLIC_KEY_BYTES + 8);
    assert_eq!(data, encode(&change).unwrap());
    assert_eq!(decode::<CommitteeChange>(&data), Ok(change));
}

fn key(n: u8) -> Vec<u8> {
    vec![n; PUBLIC_KEY_BYTES]
}
fn set_key(public_key: Vec<u8>, effective_epoch: u64) -> Vec<u8> {
    encode(&CommitteeChange::SetCommitteeKey {
        public_key,
        effective_epoch,
    })
    .unwrap()
}
fn committee_candidate() -> GovernanceCandidateConfig {
    let mut candidate = example();
    candidate.action_classes.push(ActionClassLimit {
        class: CLASS_COMMITTEE,
        max_data_bytes: 4_000,
        approval_digest: [5; 32],
    });
    candidate
}

#[test]
fn set_committee_key_rejects_bad_length() {
    let candidate = committee_candidate();
    let check = |data: &[u8]| validate_proposal(&candidate, CLASS_COMMITTEE, data);
    assert_eq!(check(&set_key(key(1), 4)), Ok(()));
    for length in [0, 1, 32, PUBLIC_KEY_BYTES - 1, PUBLIC_KEY_BYTES + 1] {
        assert_eq!(
            check(&set_key(vec![1; length], 4)),
            Err(Rule("GOVERNANCE_TOWER_KEY")),
            "{length}"
        );
    }
    // The class needs its own enablement, canonical bytes and a size bound.
    assert_eq!(
        validate_proposal(&example(), CLASS_COMMITTEE, &set_key(key(1), 4)),
        Err(Rule("GOVERNANCE_CLASS_NOT_ENABLED"))
    );
    let mut trailing = set_key(key(1), 4);
    trailing.push(0);
    assert_eq!(check(&trailing), Err(Rule("GOVERNANCE_ACTION_MALFORMED")));
    assert_eq!(check(&[]), Err(Rule("GOVERNANCE_ACTION_MALFORMED")));
    let mut small = candidate.clone();
    small.action_classes[1].max_data_bytes = 100;
    assert_eq!(
        validate_proposal(&small, CLASS_COMMITTEE, &set_key(key(1), 4)),
        Err(Rule("GOVERNANCE_ACTION_TOO_LARGE"))
    );
}

fn tower() -> TowerConfig {
    TowerConfig {
        epoch_length: 10,
        initial_committee_key_hex: hex::encode(key(7)),
        initial_effective_epoch: 0,
        max_key_age_epochs: 4,
    }
}
fn open_storage() -> (tempfile::TempDir, Arc<Storage>) {
    let dir = tempfile::tempdir().unwrap();
    let storage = Arc::new(Storage::open(dir.path().join("db")).unwrap());
    (dir, storage)
}
/// Commit what `staged` wrote to the tower namespace.
fn commit_tower(storage: &Storage, staged: &Settlement) {
    let mut batch = rocksdb::WriteBatch::default();
    for (key, value) in &staged.tower {
        batch.put(key, value);
    }
    storage.db.write(batch).unwrap();
}
/// A chain whose first block has initialised the tower, then `change` has
/// rewritten its records.
fn after_block_1(change: impl FnOnce(&mut Settlement)) -> (tempfile::TempDir, Arc<Storage>) {
    let (dir, storage) = open_storage();
    let mut staged = Settlement::new(storage.clone());
    record_checkpoint(&mut staged, &tower(), 1, [1; 32]).unwrap();
    commit_tower(&storage, &staged);
    let mut staged = Settlement::new(storage.clone());
    change(&mut staged);
    commit_tower(&storage, &staged);
    (dir, storage)
}
fn status_of(
    certified_height: u64,
    last_certified_epoch: Option<u64>,
    frozen: bool,
) -> TowerStatus {
    TowerStatus {
        schema: 1,
        certified_height,
        last_certified_epoch,
        frozen,
    }
}
fn keys_of(
    current: Vec<u8>,
    current_effective_epoch: u64,
    pending: Option<(Vec<u8>, u64)>,
) -> CommitteeKeyRecord {
    CommitteeKeyRecord {
        schema: 1,
        current,
        current_effective_epoch,
        floor_epoch: 0,
        pending,
    }
}
fn reanchor(
    storage: &Arc<Storage>,
    public_key: Vec<u8>,
    effective_epoch: u64,
) -> (Result<(), Rule>, Settlement) {
    let mut staged = Settlement::new(storage.clone());
    let outcome =
        set_committee_key(Some(&tower()), &mut staged, &public_key, effective_epoch).unwrap();
    (outcome, staged)
}
fn span_of(staged: &Settlement, public_key: &[u8]) -> KeySpan {
    KeySpan::decode(&staged.tower[span_key(&key_id(public_key)).as_bytes()]).unwrap()
}

#[test]
fn set_committee_key_inactive_without_tower() {
    let (_dir, storage) = open_storage();
    let mut staged = Settlement::new(storage);
    assert_eq!(
        set_committee_key(None, &mut staged, &key(1), 4).unwrap(),
        Err(Rule("GOVERNANCE_TOWER_INACTIVE"))
    );
    assert!(staged.tower.is_empty());
}

#[test]
fn set_committee_key_rejects_stale_epoch() {
    let stale = Err(Rule("GOVERNANCE_TOWER_EPOCH"));
    // Nothing certified: the floor is the current key's first epoch.
    let (_dir, storage) = after_block_1(|staged| {
        stage_key_record(staged, &keys_of(key(7), 4, None)).unwrap();
    });
    for epoch in [0, 3] {
        let (outcome, staged) = reanchor(&storage, key(1), epoch);
        assert_eq!(outcome, stale, "{epoch}");
        assert!(staged.tower.is_empty(), "a refusal stages nothing");
    }
    assert_eq!(reanchor(&storage, key(1), 4).0, Ok(()));
    // Certified through epoch 5: the floor is the next epoch, 6.
    let (_dir, storage) = after_block_1(|staged| {
        stage_status(staged, &status_of(50, Some(5), false)).unwrap();
        stage_key_record(staged, &keys_of(key(7), 2, None)).unwrap();
    });
    for epoch in [2, 5] {
        assert_eq!(reanchor(&storage, key(1), epoch).0, stale, "{epoch}");
    }
    assert_eq!(reanchor(&storage, key(1), 6).0, Ok(()));
    assert_eq!(reanchor(&storage, key(2), u64::MAX).0, Ok(()));
    // Epoch u64::MAX certified: no epoch is left.
    let (_dir, storage) = after_block_1(|staged| {
        stage_status(staged, &status_of(50, Some(u64::MAX), false)).unwrap();
    });
    assert_eq!(reanchor(&storage, key(1), u64::MAX).0, stale);
}

#[test]
fn set_committee_key_rejects_reused_key() {
    let reused = Err(Rule("GOVERNANCE_TOWER_KEY_REUSED"));
    let (_dir, storage) = after_block_1(|staged| {
        // A pending key, and a retired key that has a closed span.
        stage_key_record(staged, &keys_of(key(2), 1, Some((key(3), 6)))).unwrap();
        crate::tower_state::open_span(staged, &key_id(&key(2)), 1).unwrap();
        crate::tower_state::open_span(staged, &key_id(&key(3)), 6).unwrap();
        crate::tower_state::stage(
            staged,
            &span_key(&key_id(&key(4))),
            KeySpan {
                schema: 1,
                effective_epoch: 0,
                until_epoch: Some(1),
            }
            .encode()
            .unwrap(),
        );
    });
    // The current key, the pending key, a retired key, the configured
    // initial key (its span is recorded) and the pending key's span.
    for reused_key in [key(2), key(3), key(4), key(7)] {
        let (outcome, staged) = reanchor(&storage, reused_key.clone(), 6);
        assert_eq!(outcome, reused, "{}", reused_key[0]);
        assert!(staged.tower.is_empty(), "a refusal stages nothing");
    }
    assert_eq!(reanchor(&storage, key(5), 6).0, Ok(()));
    // Before any block, the initial key reads as having a span.
    let (_dir, empty) = open_storage();
    assert_eq!(reanchor(&empty, key(7), 0).0, reused);
}

#[test]
fn set_committee_key_closes_spans_and_opens_new() {
    // Key 2 is current from epoch 1; key 3 is pending from epoch 6; the
    // chain is frozen and certified through epoch 2.
    let (_dir, storage) = after_block_1(|staged| {
        stage_status(staged, &status_of(20, Some(2), true)).unwrap();
        stage_key_record(staged, &keys_of(key(2), 1, Some((key(3), 6)))).unwrap();
        crate::tower_state::open_span(staged, &key_id(&key(2)), 1).unwrap();
        crate::tower_state::open_span(staged, &key_id(&key(3)), 6).unwrap();
    });
    let (outcome, staged) = reanchor(&storage, key(4), 8);
    assert_eq!(outcome, Ok(()));
    // Rulings R27/R28: the floor is epoch 3, the first the outgoing keys did
    // not certify. The current key closes there, not at the new key's first
    // epoch; the pending key never certified, so its span is empty.
    assert_eq!(
        span_of(&staged, &key(2)),
        KeySpan { schema: 1, effective_epoch: 1, until_epoch: Some(3) }
    );
    assert_eq!(
        span_of(&staged, &key(3)),
        KeySpan { schema: 1, effective_epoch: 6, until_epoch: Some(6) }
    );
    assert_eq!(span_of(&staged, &key(4)), KeySpan::open(8));
    let mut expected = keys_of(key(4), 8, None);
    expected.floor_epoch = 3;
    assert_eq!(
        CommitteeKeyRecord::decode(&staged.tower[KEY_KEY.as_bytes()]).unwrap(),
        expected
    );
    // Ruling R29: the new key's bytes are kept by id.
    assert_eq!(
        staged.tower[crate::tower_state::anchor_key(&key_id(&key(4))).as_bytes()],
        key(4)
    );
    // Unfrozen, with certification untouched.
    assert_eq!(
        TowerStatus::decode(&staged.tower[STATUS_KEY.as_bytes()]).unwrap(),
        status_of(20, Some(2), false)
    );
    // Nothing else is written: three spans, the anchored key, the key record
    // and the status.
    assert_eq!(staged.tower.len(), 6);

    // A pending key that takes effect after the new key closes at its own
    // first epoch, so its span covers nothing.
    let (outcome, staged) = reanchor(&storage, key(4), 3);
    assert_eq!(outcome, Ok(()));
    assert_eq!(
        span_of(&staged, &key(2)),
        KeySpan { schema: 1, effective_epoch: 1, until_epoch: Some(3) }
    );
    assert_eq!(
        span_of(&staged, &key(3)),
        KeySpan { schema: 1, effective_epoch: 6, until_epoch: Some(6) }
    );
    assert!(!span_of(&staged, &key(3)).covers(6));
    assert_eq!(span_of(&staged, &key(4)), KeySpan::open(3));
}

#[test]
fn set_committee_key_before_block_1() {
    // Nothing is stored: the initial values are read, as the first block
    // will write them.
    let (_dir, empty) = open_storage();
    let (outcome, before) = reanchor(&empty, key(9), 0);
    assert_eq!(outcome, Ok(()));
    let initial = key(7);
    assert_eq!(
        span_of(&before, &initial),
        KeySpan { schema: 1, effective_epoch: 0, until_epoch: Some(0) }
    );
    assert_eq!(span_of(&before, &key(9)), KeySpan::open(0));
    assert_eq!(
        CommitteeKeyRecord::decode(&before.tower[KEY_KEY.as_bytes()]).unwrap(),
        keys_of(key(9), 0, None)
    );
    assert_eq!(
        TowerStatus::decode(&before.tower[STATUS_KEY.as_bytes()]).unwrap(),
        TowerStatus::initial()
    );
    // The same re-anchor after block 1 has recorded the initial state
    // stages the same records.
    let (_dir, recorded) = after_block_1(|_| {});
    let (outcome, after) = reanchor(&recorded, key(9), 0);
    assert_eq!(outcome, Ok(()));
    assert_eq!(before.tower, after.tower);
}
