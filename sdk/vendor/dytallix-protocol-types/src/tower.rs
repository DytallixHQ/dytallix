//! Tower checkpoint-certificate wire types and signed-message builders.
//!
//! Fixed-width encodings, fields in declared order, integers u64 big-endian:
//! - certificate (3,422 B): version u8, epoch, height, block_hash[32], digest[32],
//!   key_id[32], signature[3,309].
//! - rotation (5,302 B): version u8, effective_epoch, new_key[1,952],
//!   signer_key_id[32], signature[3,309].
//! - conflict (6,844 B): two certificates, `first.encode() || second.encode()`.
//!
//! `digest` is 32 opaque bytes. This module neither verifies signatures nor checks
//! key or signature lengths on construction; `decode` fixes them by total length.
//! A `chain_id` is signed as a u16 big-endian length then its UTF-8 bytes.

use crate::hash::sha3_256;

/// Domain prefix of the checkpoint-certificate signed message.
pub const CERTIFICATE_DOMAIN: &[u8] = b"dytallix/checkpoint-certificate/v1";
/// Domain prefix of the committee-rotation signed message.
pub const ROTATION_DOMAIN: &[u8] = b"dytallix/committee-rotation/v1";

/// ML-DSA-65 public key size.
pub const PUBLIC_KEY_BYTES: usize = 1952;
/// ML-DSA-65 signature size.
pub const SIGNATURE_BYTES: usize = 3309;
/// Encoded certificate size: 1 + 8 + 8 + 32 + 32 + 32 + 3,309.
pub const CERTIFICATE_BYTES: usize = 3422;
/// Encoded rotation size: 1 + 8 + 1,952 + 32 + 3,309.
pub const ROTATION_BYTES: usize = 5302;
/// Encoded conflict size: two certificates.
pub const CONFLICT_BYTES: usize = 6844;

/// The only wire version.
const VERSION: u8 = 1;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum TowerWireError {
    /// Input is not the exact fixed length.
    Length,
    /// Unknown wire version.
    Version,
    /// A public key is not 1,952 bytes.
    KeyLength,
    /// A signature is not 3,309 bytes.
    SignatureLength,
    /// The chain id is longer than a u16 length prefix can carry.
    ChainId,
}

impl std::fmt::Display for TowerWireError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(match self {
            Self::Length => "tower wire: wrong length",
            Self::Version => "tower wire: unknown version",
            Self::KeyLength => "tower wire: wrong public key length",
            Self::SignatureLength => "tower wire: wrong signature length",
            Self::ChainId => "tower wire: chain id longer than 65535 bytes",
        })
    }
}

impl std::error::Error for TowerWireError {}

/// `key_id = SHA3-256(public_key)`.
pub fn key_id(public_key: &[u8]) -> [u8; 32] {
    sha3_256(public_key)
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct CheckpointCertificate {
    pub version: u8,
    pub epoch: u64,
    pub height: u64,
    pub block_hash: [u8; 32],
    pub digest: [u8; 32],
    pub key_id: [u8; 32],
    pub signature: Vec<u8>,
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct CommitteeRotation {
    pub version: u8,
    pub effective_epoch: u64,
    pub new_key: Vec<u8>,
    pub signer_key_id: [u8; 32],
    pub signature: Vec<u8>,
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct CertificateConflict {
    pub first: CheckpointCertificate,
    pub second: CheckpointCertificate,
}

/// Domain, u16be chain id length, chain id bytes.
fn message_prefix(domain: &[u8], chain_id: &str) -> Result<Vec<u8>, TowerWireError> {
    let len = u16::try_from(chain_id.len()).map_err(|_| TowerWireError::ChainId)?;
    let mut out = Vec::with_capacity(domain.len() + 2 + chain_id.len() + 8);
    out.extend_from_slice(domain);
    out.extend_from_slice(&len.to_be_bytes());
    out.extend_from_slice(chain_id.as_bytes());
    Ok(out)
}

fn array32(bytes: &[u8]) -> [u8; 32] {
    let mut a = [0u8; 32];
    a.copy_from_slice(bytes);
    a
}

fn be_u64(bytes: &[u8]) -> u64 {
    let mut a = [0u8; 8];
    a.copy_from_slice(bytes);
    u64::from_be_bytes(a)
}

fn check_version(version: u8) -> Result<(), TowerWireError> {
    if version == VERSION {
        Ok(())
    } else {
        Err(TowerWireError::Version)
    }
}

impl CheckpointCertificate {
    pub fn encode(&self) -> Vec<u8> {
        let mut out = Vec::with_capacity(CERTIFICATE_BYTES);
        out.push(self.version);
        out.extend_from_slice(&self.epoch.to_be_bytes());
        out.extend_from_slice(&self.height.to_be_bytes());
        out.extend_from_slice(&self.block_hash);
        out.extend_from_slice(&self.digest);
        out.extend_from_slice(&self.key_id);
        out.extend_from_slice(&self.signature);
        out
    }

    pub fn decode(bytes: &[u8]) -> Result<Self, TowerWireError> {
        if bytes.len() != CERTIFICATE_BYTES {
            return Err(TowerWireError::Length);
        }
        check_version(bytes[0])?;
        Ok(Self {
            version: bytes[0],
            epoch: be_u64(&bytes[1..9]),
            height: be_u64(&bytes[9..17]),
            block_hash: array32(&bytes[17..49]),
            digest: array32(&bytes[49..81]),
            key_id: array32(&bytes[81..113]),
            signature: bytes[113..].to_vec(),
        })
    }

    /// The signed message: `CERTIFICATE_DOMAIN || len16(chain_id) || chain_id ||
    /// epoch || height || block_hash || digest`.
    pub fn message(&self, chain_id: &str) -> Result<Vec<u8>, TowerWireError> {
        let mut out = message_prefix(CERTIFICATE_DOMAIN, chain_id)?;
        out.extend_from_slice(&self.epoch.to_be_bytes());
        out.extend_from_slice(&self.height.to_be_bytes());
        out.extend_from_slice(&self.block_hash);
        out.extend_from_slice(&self.digest);
        Ok(out)
    }
}

impl CommitteeRotation {
    pub fn encode(&self) -> Vec<u8> {
        let mut out = Vec::with_capacity(ROTATION_BYTES);
        out.push(self.version);
        out.extend_from_slice(&self.effective_epoch.to_be_bytes());
        out.extend_from_slice(&self.new_key);
        out.extend_from_slice(&self.signer_key_id);
        out.extend_from_slice(&self.signature);
        out
    }

    pub fn decode(bytes: &[u8]) -> Result<Self, TowerWireError> {
        if bytes.len() != ROTATION_BYTES {
            return Err(TowerWireError::Length);
        }
        check_version(bytes[0])?;
        let key_end = 9 + PUBLIC_KEY_BYTES;
        Ok(Self {
            version: bytes[0],
            effective_epoch: be_u64(&bytes[1..9]),
            new_key: bytes[9..key_end].to_vec(),
            signer_key_id: array32(&bytes[key_end..key_end + 32]),
            signature: bytes[key_end + 32..].to_vec(),
        })
    }

    /// The signed message: `ROTATION_DOMAIN || len16(chain_id) || chain_id ||
    /// effective_epoch || new_key`.
    pub fn message(&self, chain_id: &str) -> Result<Vec<u8>, TowerWireError> {
        let mut out = message_prefix(ROTATION_DOMAIN, chain_id)?;
        out.extend_from_slice(&self.effective_epoch.to_be_bytes());
        out.extend_from_slice(&self.new_key);
        Ok(out)
    }
}

impl CertificateConflict {
    pub fn encode(&self) -> Vec<u8> {
        let mut out = Vec::with_capacity(CONFLICT_BYTES);
        out.extend_from_slice(&self.first.encode());
        out.extend_from_slice(&self.second.encode());
        out
    }

    pub fn decode(bytes: &[u8]) -> Result<Self, TowerWireError> {
        if bytes.len() != CONFLICT_BYTES {
            return Err(TowerWireError::Length);
        }
        let (first, second) = bytes.split_at(CERTIFICATE_BYTES);
        Ok(Self {
            first: CheckpointCertificate::decode(first)?,
            second: CheckpointCertificate::decode(second)?,
        })
    }
}

#[cfg(test)]
#[path = "tower_tests.rs"]
mod tests;
