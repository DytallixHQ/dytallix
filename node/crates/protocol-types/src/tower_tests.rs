use super::*;
use sha3::{Digest, Sha3_256};

fn certificate() -> CheckpointCertificate {
    CheckpointCertificate {
        version: 1,
        epoch: 7,
        height: 5040,
        block_hash: [0x11; 32],
        digest: [0x22; 32],
        key_id: [0x33; 32],
        signature: vec![0x44; SIGNATURE_BYTES],
    }
}

fn rotation() -> CommitteeRotation {
    CommitteeRotation {
        version: 1,
        effective_epoch: 9,
        new_key: vec![0x55; PUBLIC_KEY_BYTES],
        signer_key_id: [0x66; 32],
        signature: vec![0x77; SIGNATURE_BYTES],
    }
}

#[test]
fn certificate_round_trip_is_exact() {
    let c = certificate();
    let bytes = c.encode();
    assert_eq!(bytes.len(), 3422);
    assert_eq!(CheckpointCertificate::decode(&bytes), Ok(c));
}

#[test]
fn rotation_round_trip_is_exact() {
    let r = rotation();
    let bytes = r.encode();
    assert_eq!(bytes.len(), 5302);
    assert_eq!(CommitteeRotation::decode(&bytes), Ok(r));
}

#[test]
fn conflict_round_trip_is_exact() {
    let mut second = certificate();
    second.digest = [0x99; 32];
    let x = CertificateConflict {
        first: certificate(),
        second,
    };
    let bytes = x.encode();
    assert_eq!(bytes.len(), 6844);
    assert_eq!(&bytes[..CERTIFICATE_BYTES], &x.first.encode()[..]);
    assert_eq!(&bytes[CERTIFICATE_BYTES..], &x.second.encode()[..]);
    assert_eq!(CertificateConflict::decode(&bytes), Ok(x));
}

#[test]
fn decode_rejects_wrong_length() {
    let c = certificate().encode();
    let r = rotation().encode();
    let x = CertificateConflict {
        first: certificate(),
        second: certificate(),
    }
    .encode();
    for len in [CERTIFICATE_BYTES - 1, CERTIFICATE_BYTES + 1] {
        let mut b = c.clone();
        b.resize(len, 0);
        assert_eq!(
            CheckpointCertificate::decode(&b),
            Err(TowerWireError::Length)
        );
    }
    for len in [ROTATION_BYTES - 1, ROTATION_BYTES + 1] {
        let mut b = r.clone();
        b.resize(len, 0);
        assert_eq!(CommitteeRotation::decode(&b), Err(TowerWireError::Length));
    }
    for len in [CONFLICT_BYTES - 1, CONFLICT_BYTES + 1] {
        let mut b = x.clone();
        b.resize(len, 0);
        assert_eq!(CertificateConflict::decode(&b), Err(TowerWireError::Length));
    }
    assert_eq!(
        CheckpointCertificate::decode(&[]),
        Err(TowerWireError::Length)
    );
}

#[test]
fn decode_rejects_unknown_version() {
    let mut c = certificate();
    c.version = 2;
    assert_eq!(
        CheckpointCertificate::decode(&c.encode()),
        Err(TowerWireError::Version)
    );
    let mut r = rotation();
    r.version = 2;
    assert_eq!(
        CommitteeRotation::decode(&r.encode()),
        Err(TowerWireError::Version)
    );
    let mut bad = certificate();
    bad.version = 2;
    let x = CertificateConflict {
        first: certificate(),
        second: bad,
    };
    assert_eq!(
        CertificateConflict::decode(&x.encode()),
        Err(TowerWireError::Version)
    );
}

#[test]
fn certificate_message_layout() {
    let mut c = certificate();
    c.block_hash = [0x11; 32];
    c.digest = [0x22; 32];
    let mut expected = Vec::new();
    expected.extend_from_slice(CERTIFICATE_DOMAIN);
    expected.extend_from_slice(&[0x00, 0x0b]);
    expected.extend_from_slice(b"dyt-local-1");
    expected.extend_from_slice(&7u64.to_be_bytes());
    expected.extend_from_slice(&5040u64.to_be_bytes());
    expected.extend_from_slice(&[0x11; 32]);
    expected.extend_from_slice(&[0x22; 32]);
    assert_eq!(c.message("dyt-local-1"), Ok(expected));
}

#[test]
fn rotation_message_layout() {
    let r = rotation();
    let mut expected = Vec::new();
    expected.extend_from_slice(ROTATION_DOMAIN);
    expected.extend_from_slice(&[0x00, 0x0b]);
    expected.extend_from_slice(b"dyt-local-1");
    expected.extend_from_slice(&9u64.to_be_bytes());
    expected.extend_from_slice(&r.new_key);
    assert_eq!(r.message("dyt-local-1"), Ok(expected));
}

#[test]
fn message_rejects_chain_id_over_u16() {
    let long = "a".repeat(65_536);
    assert_eq!(certificate().message(&long), Err(TowerWireError::ChainId));
    assert_eq!(rotation().message(&long), Err(TowerWireError::ChainId));
    let max = "a".repeat(65_535);
    assert!(certificate().message(&max).is_ok());
    assert!(rotation().message(&max).is_ok());
}

#[test]
fn key_id_is_sha3_256() {
    let key = [0u8; PUBLIC_KEY_BYTES];
    let expected: [u8; 32] = Sha3_256::digest(key).into();
    assert_eq!(key_id(&key), expected);
}

// The committee key record state-proof vector (Ruling R35). Go's light client
// (internal/towerlight) reads it to check its port of the state proof and
// its decoding of the record. Check mode by default; TOWER_WRITE_VECTORS=1
// rewrites the file.

/// The stored record's canonical JSON, in the field order the chain writes
/// (node tower_state.rs `CommitteeKeyRecord`): a current key from epoch 5,
/// a floor at epoch 4 and a pending key from epoch 9.
fn vector_record() -> Vec<u8> {
    let current: Vec<u8> = (0..1952u32).map(|i| (3 + 7 * i) as u8).collect();
    let pending: Vec<u8> = (0..1952u32).map(|i| (5 + 11 * i) as u8).collect();
    format!(
        "{{\"schema\":1,\"current\":\"{}\",\"current_effective_epoch\":5,\"floor_epoch\":4,\"pending\":{{\"key\":\"{}\",\"effective_epoch\":9}}}}",
        hex::encode(current),
        hex::encode(pending)
    )
    .into_bytes()
}

fn bit_of(hash: &[u8; 32], index: usize) -> bool {
    (hash[index / 8] >> (7 - index % 8)) & 1 == 1
}

/// A depth-two proof of the record under `consensus:tower:v1:key`: a Null
/// sibling, then an internal node of two account leaves on the other side
/// of bit 0, at state height 41, with a genesis application hash too.
fn state_proof_vector() -> std::collections::BTreeMap<&'static str, String> {
    use crate::state_proof::*;
    let key = b"consensus:tower:v1:key".to_vec();
    let value = vector_record();
    let path = key_hash(&key);
    let mut accounts: Vec<Vec<u8>> = Vec::new();
    for i in 0u32.. {
        let candidate = format!("acct:{i}").into_bytes();
        let hash = key_hash(&candidate);
        if bit_of(&hash, 0) != bit_of(&path, 0)
            && accounts
                .iter()
                .all(|a| bit_of(&key_hash(a), 1) != bit_of(&hash, 1))
        {
            accounts.push(candidate);
        }
        if accounts.len() == 2 {
            break;
        }
    }
    accounts.sort_by_key(|a| bit_of(&key_hash(a), 1));
    let leaves: Vec<LeafNode> = accounts
        .iter()
        .map(|a| LeafNode {
            key_hash: key_hash(a),
            value_hash: value_hash(a),
        })
        .collect();
    let other = InternalNode {
        left_child: leaves[0].hash(),
        right_child: leaves[1].hash(),
    };
    let leaf = LeafNode {
        key_hash: path,
        value_hash: value_hash(&value),
    };
    let proof = SparseMerkleProof {
        leaf: Some(leaf),
        siblings: vec![ProofNode::Null, ProofNode::Internal(other)],
        phantom_hasher: (),
    };
    // Recompute the root the way `verify` walks: bottom sibling first.
    let join = |left: [u8; 32], right: [u8; 32]| -> [u8; 32] {
        InternalNode {
            left_child: left,
            right_child: right,
        }
        .hash()
    };
    let lower = if bit_of(&path, 1) {
        join(ProofNode::Null.hash(), leaf.hash())
    } else {
        join(leaf.hash(), ProofNode::Null.hash())
    };
    let root = if bit_of(&path, 0) {
        join(other.hash(), lower)
    } else {
        join(lower, other.hash())
    };
    let anchor = Anchor {
        version: 1,
        height: 41,
        engine_hash: "ab".repeat(32),
        parent_engine_hash: "cd".repeat(32),
        time_seconds: 1_790_000_123,
        time_nanos: 456_789,
        input_digest: "01".repeat(32),
        result_digest: "23".repeat(32),
        prior_app_hash: "45".repeat(32),
    };
    let app = app_hash(41, &root, Some(&anchor)).unwrap();
    let view = StateProofView {
        version: VIEW_VERSION,
        tree: TREE.into(),
        height: 41,
        key: hex::encode(&key),
        value: Some(base64_standard(&value)),
        leaf: Some(hex::encode(Sha3_256::digest(&value))),
        state_root: hex::encode(root),
        anchor: Some(anchor),
        app_hash: hex::encode(app),
        proof,
    };
    view.verify(Some(&value), &app).unwrap();
    let genesis_root = [7u8; 32];
    std::collections::BTreeMap::from([
        ("app_hash_hex", hex::encode(app)),
        (
            "generator",
            "dytallix-protocol-types tower_tests::state_proof_vector (TOWER_WRITE_VECTORS=1)".into(),
        ),
        (
            "genesis_app_hash_hex",
            hex::encode(app_hash(0, &genesis_root, None).unwrap()),
        ),
        ("genesis_root_hex", hex::encode(genesis_root)),
        (
            "view_json_hex",
            hex::encode(serde_json::to_vec(&view).unwrap()),
        ),
    ])
}

/// Standard base64 with padding, as the node writes state proof values.
fn base64_standard(bytes: &[u8]) -> String {
    const ALPHABET: &[u8; 64] =
        b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
    let mut out = String::new();
    for chunk in bytes.chunks(3) {
        let n = chunk.iter().fold(0u32, |n, b| n << 8 | u32::from(*b)) << (8 * (3 - chunk.len()));
        for i in 0..4 {
            if i <= chunk.len() {
                out.push(ALPHABET[(n >> (18 - 6 * i) & 63) as usize] as char);
            } else {
                out.push('=');
            }
        }
    }
    out
}

#[test]
fn writes_state_proof_vector() {
    let path = std::path::PathBuf::from(env!("CARGO_MANIFEST_DIR"))
        .join("testdata/state_proof_vector.json");
    let rendered = format!(
        "{}\n",
        serde_json::to_string_pretty(&state_proof_vector()).unwrap()
    );
    if std::env::var("TOWER_WRITE_VECTORS").as_deref() == Ok("1") {
        std::fs::write(&path, &rendered).unwrap();
        return;
    }
    let text = std::fs::read_to_string(&path)
        .expect("state proof vector; regenerate with TOWER_WRITE_VECTORS=1");
    assert_eq!(text, rendered, "regenerate with TOWER_WRITE_VECTORS=1");
}
