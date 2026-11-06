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
