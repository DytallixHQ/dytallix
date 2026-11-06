//! Tower signature verification: pure ML-DSA-65 (FIPS 204) with an empty context.
//!
//! This checks one signature over a caller-built message (see
//! `dytallix_protocol_types::tower`). It does not decide whether the signing key
//! is in the committee, or whether the epoch or height is acceptable.

use fips204::ml_dsa_65;
use fips204::traits::{SerDes, Verifier};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum TowerVerifyError {
    /// The public key is not 1,952 bytes.
    KeyLength,
    /// The signature is not 3,309 bytes.
    SignatureLength,
    /// The key is malformed or the signature does not verify.
    Invalid,
}

impl std::fmt::Display for TowerVerifyError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(match self {
            Self::KeyLength => "tower verify: wrong public key length",
            Self::SignatureLength => "tower verify: wrong signature length",
            Self::Invalid => "tower verify: invalid signature",
        })
    }
}

impl std::error::Error for TowerVerifyError {}

/// Verify an ML-DSA-65 signature over `message` with an empty context.
pub fn verify(public_key: &[u8], message: &[u8], signature: &[u8]) -> Result<(), TowerVerifyError> {
    let pk_bytes: [u8; ml_dsa_65::PK_LEN] = public_key
        .try_into()
        .map_err(|_| TowerVerifyError::KeyLength)?;
    let sig_bytes: [u8; ml_dsa_65::SIG_LEN] = signature
        .try_into()
        .map_err(|_| TowerVerifyError::SignatureLength)?;
    let pk =
        ml_dsa_65::PublicKey::try_from_bytes(pk_bytes).map_err(|_| TowerVerifyError::Invalid)?;
    if crate::stats::measured(|| pk.verify(message, &sig_bytes, &[])) {
        Ok(())
    } else {
        Err(TowerVerifyError::Invalid)
    }
}

#[cfg(test)]
#[path = "tower_tests.rs"]
mod tests;
