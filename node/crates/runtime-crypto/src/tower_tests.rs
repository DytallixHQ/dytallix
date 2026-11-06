use super::*;
use dytallix_protocol_types::tower::{
    key_id, CheckpointCertificate, CommitteeRotation, CERTIFICATE_BYTES, PUBLIC_KEY_BYTES,
    ROTATION_BYTES, SIGNATURE_BYTES,
};
use fips204::ml_dsa_65;
use fips204::traits::{KeyGen, SerDes, Signer};
use std::path::PathBuf;

const CHAIN_ID: &str = "dyt-local-1";
const SIGNER_SEED: [u8; 32] = [7u8; 32];
const NEW_KEY_SEED: [u8; 32] = [8u8; 32];
const SIGN_SEED: [u8; 32] = [9u8; 32];

fn keypair(seed: &[u8; 32]) -> (Vec<u8>, ml_dsa_65::PrivateKey) {
    let (pk, sk) = ml_dsa_65::KG::keygen_from_seed(seed);
    (pk.into_bytes().to_vec(), sk)
}

/// Deterministic signature, so the committed vectors are reproducible.
fn sign(sk: &ml_dsa_65::PrivateKey, msg: &[u8]) -> Vec<u8> {
    sk.try_sign_with_seed(&SIGN_SEED, msg, &[])
        .unwrap()
        .to_vec()
}

fn signed_certificate(pk: &[u8], sk: &ml_dsa_65::PrivateKey) -> CheckpointCertificate {
    let mut c = CheckpointCertificate {
        version: 1,
        epoch: 7,
        height: 5040,
        block_hash: [0x11; 32],
        digest: [0x22; 32],
        key_id: key_id(pk),
        signature: vec![0; SIGNATURE_BYTES],
    };
    c.signature = sign(sk, &c.message(CHAIN_ID).unwrap());
    c
}

fn signed_rotation(
    signer_pk: &[u8],
    sk: &ml_dsa_65::PrivateKey,
    new_key: Vec<u8>,
) -> CommitteeRotation {
    let mut r = CommitteeRotation {
        version: 1,
        effective_epoch: 9,
        new_key,
        signer_key_id: key_id(signer_pk),
        signature: vec![0; SIGNATURE_BYTES],
    };
    r.signature = sign(sk, &r.message(CHAIN_ID).unwrap());
    r
}

#[test]
fn verify_accepts_valid() {
    let (pk, sk) = keypair(&SIGNER_SEED);
    let c = signed_certificate(&pk, &sk);
    let msg = c.message(CHAIN_ID).unwrap();
    assert_eq!(verify(&pk, &msg, &c.signature), Ok(()));
}

#[test]
fn verify_rejects_flipped_message_bit() {
    let (pk, sk) = keypair(&SIGNER_SEED);
    let c = signed_certificate(&pk, &sk);
    let mut msg = c.message(CHAIN_ID).unwrap();
    let last = msg.len() - 1;
    msg[last] ^= 1;
    assert_eq!(
        verify(&pk, &msg, &c.signature),
        Err(TowerVerifyError::Invalid)
    );
}

#[test]
fn verify_rejects_wrong_key() {
    let (pk, sk) = keypair(&SIGNER_SEED);
    let (other_pk, _) = keypair(&NEW_KEY_SEED);
    let c = signed_certificate(&pk, &sk);
    let msg = c.message(CHAIN_ID).unwrap();
    assert_eq!(
        verify(&other_pk, &msg, &c.signature),
        Err(TowerVerifyError::Invalid)
    );
}

#[test]
fn verify_rejects_short_signature() {
    let (pk, sk) = keypair(&SIGNER_SEED);
    let c = signed_certificate(&pk, &sk);
    let msg = c.message(CHAIN_ID).unwrap();
    assert_eq!(
        verify(&pk, &msg, &c.signature[..SIGNATURE_BYTES - 1]),
        Err(TowerVerifyError::SignatureLength)
    );
    let mut long = c.signature.clone();
    long.push(0);
    assert_eq!(
        verify(&pk, &msg, &long),
        Err(TowerVerifyError::SignatureLength)
    );
    assert_eq!(
        verify(&pk, &msg, &[]),
        Err(TowerVerifyError::SignatureLength)
    );
}

#[test]
fn verify_rejects_wrong_key_length() {
    let (pk, sk) = keypair(&SIGNER_SEED);
    let c = signed_certificate(&pk, &sk);
    let msg = c.message(CHAIN_ID).unwrap();
    assert_eq!(
        verify(&pk[..PUBLIC_KEY_BYTES - 1], &msg, &c.signature),
        Err(TowerVerifyError::KeyLength)
    );
    assert_eq!(
        verify(&[], &msg, &c.signature),
        Err(TowerVerifyError::KeyLength)
    );
}

#[test]
fn verify_rejects_nonempty_context_signature() {
    // The scheme is pure ML-DSA-65 with an empty context: a signature made
    // under any other context must not verify.
    let (pk, sk) = keypair(&SIGNER_SEED);
    let c = signed_certificate(&pk, &sk);
    let msg = c.message(CHAIN_ID).unwrap();
    let other = sk.try_sign_with_seed(&SIGN_SEED, &msg, b"x").unwrap();
    assert_eq!(verify(&pk, &msg, &other), Err(TowerVerifyError::Invalid));
}

fn vectors_path() -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("../protocol-types/testdata/tower_vectors.json")
}

struct Vector {
    name: &'static str,
    public_key: Vec<u8>,
    encoded: Vec<u8>,
    expect_valid: bool,
}

fn generated_vectors() -> Vec<Vector> {
    let (pk, sk) = keypair(&SIGNER_SEED);
    let (new_pk, _) = keypair(&NEW_KEY_SEED);
    let valid = signed_certificate(&pk, &sk);
    let mut tampered = valid.clone();
    tampered.digest[0] ^= 1;
    vec![
        Vector {
            name: "certificate_valid",
            public_key: pk.clone(),
            encoded: valid.encode(),
            expect_valid: true,
        },
        Vector {
            name: "rotation_valid",
            public_key: pk.clone(),
            encoded: signed_rotation(&pk, &sk, new_pk).encode(),
            expect_valid: true,
        },
        Vector {
            name: "certificate_tampered_digest",
            public_key: pk,
            encoded: tampered.encode(),
            expect_valid: false,
        },
    ]
}

/// Decode `encoded`, rebuild the signed message and verify with `public_key`.
fn verifies(chain_id: &str, public_key: &[u8], encoded: &[u8]) -> bool {
    match encoded.len() {
        CERTIFICATE_BYTES => {
            let c = CheckpointCertificate::decode(encoded).unwrap();
            assert_eq!(c.key_id, key_id(public_key));
            verify(public_key, &c.message(chain_id).unwrap(), &c.signature).is_ok()
        }
        ROTATION_BYTES => {
            let r = CommitteeRotation::decode(encoded).unwrap();
            assert_eq!(r.signer_key_id, key_id(public_key));
            verify(public_key, &r.message(chain_id).unwrap(), &r.signature).is_ok()
        }
        n => panic!("unexpected vector length {n}"),
    }
}

/// Lowercase hex, so the runtime-crypto crate needs no `hex` dev-dependency.
fn to_hex(bytes: &[u8]) -> String {
    bytes.iter().map(|b| format!("{b:02x}")).collect()
}

fn from_hex(text: &str) -> Vec<u8> {
    assert!(text.len() % 2 == 0, "odd hex length");
    (0..text.len())
        .step_by(2)
        .map(|i| u8::from_str_radix(&text[i..i + 2], 16).expect("hex digit"))
        .collect()
}

/// The vector file: a JSON array of flat objects with keys in sorted order,
/// two-space indent and a trailing newline (the layout `serde_json` pretty
/// printing gives, which the Go test reads with `encoding/json`).
fn render_vectors(vectors: &[Vector]) -> String {
    let objects: Vec<String> = vectors
        .iter()
        .map(|v| {
            format!(
                "  {{\n    \"chain_id\": \"{CHAIN_ID}\",\n    \"encoded_hex\": \"{}\",\n    \"expect_valid\": {},\n    \"name\": \"{}\",\n    \"public_key_hex\": \"{}\"\n  }}",
                to_hex(&v.encoded),
                v.expect_valid,
                v.name,
                to_hex(&v.public_key)
            )
        })
        .collect();
    format!("[\n{}\n]\n", objects.join(",\n"))
}

struct Case {
    name: String,
    chain_id: String,
    public_key: Vec<u8>,
    encoded: Vec<u8>,
    expect_valid: bool,
}

/// Parse the flat array of flat objects written by `render_vectors`. Values are
/// strings without escapes (names, ids, hex) or booleans.
fn parse_vectors(text: &str) -> Vec<Case> {
    fn raw<'a>(object: &'a str, key: &str) -> &'a str {
        let marker = format!("\"{key}\": ");
        let start = object
            .find(&marker)
            .unwrap_or_else(|| panic!("missing {key}"))
            + marker.len();
        let rest = &object[start..];
        let end = rest.find(['\n', ',']).unwrap_or(rest.len());
        rest[..end].trim()
    }
    fn string(object: &str, key: &str) -> String {
        let value = raw(object, key);
        value
            .strip_prefix('"')
            .and_then(|v| v.strip_suffix('"'))
            .unwrap_or_else(|| panic!("{key} is not a string"))
            .to_string()
    }
    let body = text.trim();
    let body = body
        .strip_prefix('[')
        .and_then(|b| b.strip_suffix(']'))
        .expect("array");
    body.split("},")
        .map(|object| Case {
            name: string(object, "name"),
            chain_id: string(object, "chain_id"),
            public_key: from_hex(&string(object, "public_key_hex")),
            encoded: from_hex(&string(object, "encoded_hex")),
            expect_valid: match raw(object, "expect_valid") {
                "true" => true,
                "false" => false,
                other => panic!("expect_valid is {other}"),
            },
        })
        .collect()
}

#[test]
fn writes_cross_implementation_vectors() {
    let path = vectors_path();
    if std::env::var("TOWER_WRITE_VECTORS").as_deref() == Ok("1") {
        std::fs::create_dir_all(path.parent().unwrap()).unwrap();
        std::fs::write(&path, render_vectors(&generated_vectors())).unwrap();
        return;
    }

    let text =
        std::fs::read_to_string(&path).expect("vectors; regenerate with TOWER_WRITE_VECTORS=1");
    let file = parse_vectors(&text);
    let expected = generated_vectors();
    assert_eq!(file.len(), expected.len());
    for (case, want) in file.iter().zip(&expected) {
        assert_eq!(case.name, want.name);
        assert_eq!(case.chain_id, CHAIN_ID);
        // The key is the deterministic seed-7 key, not whatever the file claims.
        assert_eq!(case.public_key, want.public_key, "{}", want.name);
        assert_eq!(case.expect_valid, want.expect_valid, "{}", want.name);
        assert_eq!(
            verifies(CHAIN_ID, &case.public_key, &case.encoded),
            case.expect_valid,
            "{}",
            want.name
        );
    }
}
