//! The tower's state: its configuration section, the `consensus:tower:`
//! namespace and the checkpoint hashes (Towers plan 1, Task 3).
//!
//! A chain with a `tower` section in its consensus configuration records the
//! hash of the block at every multiple of the epoch length, so a checkpoint
//! certificate can later be checked against what this chain finalized. The
//! status and the committee key are initialised from the configuration the
//! first time a block is prepared. Every key is under `consensus:tower:`,
//! which is in the consensus state commitment, so the namespace is bound by
//! the application hash and travels with state sync.
//!
//! Without the section none of this runs and nothing is written.
//!
//! Stored records are canonical JSON with keys in lower-case hex, decoded
//! with the same re-encode check as every other consensus record. A stored
//! checkpoint is the 32 block hash bytes; a stored certificate or rotation is
//! its fixed wire encoding.

use crate::settlement::Settlement;
use crate::storage::state::Storage;
use anyhow::{ensure, Context, Result};
use dytallix_protocol_types::tower::{CheckpointCertificate, CommitteeRotation, PUBLIC_KEY_BYTES};
use serde::{Deserialize, Serialize};
use std::collections::BTreeMap;

/// Every tower state key starts with this.
pub const PREFIX: &str = "consensus:tower:";
pub const STATUS_KEY: &str = "consensus:tower:v1:status";
pub const KEY_KEY: &str = "consensus:tower:v1:key";
/// The records' schema.
pub const SCHEMA: u8 = 1;
const MAX_RECORD_BYTES: usize = 1 << 16;

/// The block hash recorded at `height`.
pub fn checkpoint_key(height: u64) -> String {
    format!("consensus:tower:v1:checkpoint:{height:020}")
}
/// The certificate admitted for `epoch`.
pub fn certificate_key(epoch: u64) -> String {
    format!("consensus:tower:v1:certificate:{epoch:020}")
}
/// The rotation that introduced the key with this id.
pub fn rotation_key(key_id: &[u8; 32]) -> String {
    format!("consensus:tower:v1:rotation:{}", hex::encode(key_id))
}

/// The `tower` section of the consensus configuration.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct TowerConfig {
    /// Blocks per epoch; a checkpoint is the block at each multiple.
    pub epoch_length: u64,
    /// The committee key in force from epoch 0 (ML-DSA-65, 1,952 bytes).
    pub initial_committee_key_hex: String,
    /// Epochs a key may certify after it takes effect.
    pub max_key_age_epochs: u64,
}

impl TowerConfig {
    pub fn validate(&self) -> Result<()> {
        ensure!(self.epoch_length >= 2, "Tower epoch length is below 2");
        ensure!(
            self.max_key_age_epochs >= 1,
            "Tower key age bound is below 1"
        );
        self.initial_key()?;
        Ok(())
    }
    /// The initial committee key's bytes.
    pub fn initial_key(&self) -> Result<Vec<u8>> {
        let key = hex::decode(&self.initial_committee_key_hex)
            .context("Tower committee key is not hexadecimal")?;
        ensure!(
            key.len() == PUBLIC_KEY_BYTES,
            "Tower committee key is not {PUBLIC_KEY_BYTES} bytes"
        );
        Ok(key)
    }
}

/// Where certification stands.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct TowerStatus {
    pub schema: u8,
    pub certified_height: u64,
    pub last_certified_epoch: Option<u64>,
    pub frozen: bool,
}

/// The committee key in force, and one waiting to take effect.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct CommitteeKeyRecord {
    pub schema: u8,
    #[serde(with = "hex_bytes")]
    pub current: Vec<u8>,
    pub current_effective_epoch: u64,
    /// The next key and the first epoch it certifies.
    #[serde(with = "pending")]
    pub pending: Option<(Vec<u8>, u64)>,
}

mod hex_bytes {
    use serde::{de::Error, Deserialize, Deserializer, Serializer};
    pub fn serialize<S: Serializer>(value: &[u8], serializer: S) -> Result<S::Ok, S::Error> {
        serializer.serialize_str(&hex::encode(value))
    }
    pub fn deserialize<'de, D: Deserializer<'de>>(deserializer: D) -> Result<Vec<u8>, D::Error> {
        hex::decode(String::deserialize(deserializer)?).map_err(D::Error::custom)
    }
}

mod pending {
    use serde::{de::Error, Deserialize, Deserializer, Serialize, Serializer};
    #[derive(Serialize, Deserialize)]
    #[serde(deny_unknown_fields)]
    struct Wire {
        key: String,
        effective_epoch: u64,
    }
    pub fn serialize<S: Serializer>(
        value: &Option<(Vec<u8>, u64)>,
        serializer: S,
    ) -> Result<S::Ok, S::Error> {
        value
            .as_ref()
            .map(|(key, effective_epoch)| Wire {
                key: hex::encode(key),
                effective_epoch: *effective_epoch,
            })
            .serialize(serializer)
    }
    pub fn deserialize<'de, D: Deserializer<'de>>(
        deserializer: D,
    ) -> Result<Option<(Vec<u8>, u64)>, D::Error> {
        Option::<Wire>::deserialize(deserializer)?
            .map(|wire| {
                hex::decode(wire.key)
                    .map(|key| (key, wire.effective_epoch))
                    .map_err(D::Error::custom)
            })
            .transpose()
    }
}

/// A stored record: bounded, canonical and valid.
fn decode_canonical<T: Serialize + for<'de> Deserialize<'de>>(bytes: &[u8]) -> Result<T> {
    ensure!(
        bytes.len() <= MAX_RECORD_BYTES,
        "Tower record exceeds its bound"
    );
    let record: T = serde_json::from_slice(bytes)?;
    ensure!(
        serde_json::to_vec(&record)? == bytes,
        "Tower record is not canonical"
    );
    Ok(record)
}

impl TowerStatus {
    /// The status before any certificate.
    pub fn initial() -> Self {
        Self {
            schema: SCHEMA,
            certified_height: 0,
            last_certified_epoch: None,
            frozen: false,
        }
    }
    pub fn validate(&self) -> Result<()> {
        ensure!(self.schema == SCHEMA, "Tower status schema");
        Ok(())
    }
    pub fn encode(&self) -> Result<Vec<u8>> {
        self.validate()?;
        Ok(serde_json::to_vec(self)?)
    }
    pub fn decode(bytes: &[u8]) -> Result<Self> {
        let record: Self = decode_canonical(bytes)?;
        record.validate()?;
        Ok(record)
    }
}

impl CommitteeKeyRecord {
    /// The record from the configuration's key, in force from epoch 0.
    pub fn initial(config: &TowerConfig) -> Result<Self> {
        Ok(Self {
            schema: SCHEMA,
            current: config.initial_key()?,
            current_effective_epoch: 0,
            pending: None,
        })
    }
    pub fn validate(&self) -> Result<()> {
        ensure!(self.schema == SCHEMA, "Tower key record schema");
        ensure!(
            self.current.len() == PUBLIC_KEY_BYTES
                && self
                    .pending
                    .as_ref()
                    .is_none_or(|(key, _)| key.len() == PUBLIC_KEY_BYTES),
            "Tower key record holds a key of the wrong size"
        );
        Ok(())
    }
    pub fn encode(&self) -> Result<Vec<u8>> {
        self.validate()?;
        Ok(serde_json::to_vec(self)?)
    }
    pub fn decode(bytes: &[u8]) -> Result<Self> {
        let record: Self = decode_canonical(bytes)?;
        record.validate()?;
        Ok(record)
    }
}

/// The key that certifies `epoch`: the pending key from its first epoch on,
/// else the current key.
pub fn key_for_epoch(rec: &CommitteeKeyRecord, epoch: u64) -> &[u8] {
    match &rec.pending {
        Some((key, from)) if epoch >= *from => key,
        _ => &rec.current,
    }
}

/// A read-only view of the tower's state: what the block being prepared has
/// staged so far, then what is stored. It owns a copy of the staged entries,
/// so it can be held while the settlement it came from is written.
pub struct TowerView<'a> {
    storage: &'a Storage,
    staged: BTreeMap<Vec<u8>, Vec<u8>>,
}

impl<'a> TowerView<'a> {
    /// Only what is committed.
    pub fn committed(storage: &'a Storage) -> Self {
        Self {
            storage,
            staged: BTreeMap::new(),
        }
    }
    /// What `staged` has written for this block, over what `storage` holds.
    pub(crate) fn new(storage: &'a Storage, staged: &Settlement) -> Self {
        Self {
            storage,
            staged: staged.tower.clone(),
        }
    }
    fn get(&self, key: &str) -> Result<Option<Vec<u8>>> {
        match self.staged.get(key.as_bytes()) {
            Some(value) => Ok(Some(value.clone())),
            None => Ok(self.storage.db.get(key)?),
        }
    }
    pub fn status(&self) -> Result<Option<TowerStatus>> {
        self.get(STATUS_KEY)?
            .map(|raw| TowerStatus::decode(&raw))
            .transpose()
    }
    pub fn key_record(&self) -> Result<Option<CommitteeKeyRecord>> {
        self.get(KEY_KEY)?
            .map(|raw| CommitteeKeyRecord::decode(&raw))
            .transpose()
    }
    /// The hash of the block recorded at `height`, if it was a checkpoint.
    pub fn checkpoint_hash(&self, height: u64) -> Result<Option<[u8; 32]>> {
        self.get(&checkpoint_key(height))?
            .map(|raw| {
                <[u8; 32]>::try_from(raw.as_slice())
                    .map_err(|_| anyhow::anyhow!("Tower checkpoint is not 32 bytes"))
            })
            .transpose()
    }
    pub fn certificate(&self, epoch: u64) -> Result<Option<CheckpointCertificate>> {
        self.get(&certificate_key(epoch))?
            .map(|raw| {
                let certificate = CheckpointCertificate::decode(&raw)
                    .map_err(|e| anyhow::anyhow!("Tower certificate: {e}"))?;
                ensure!(
                    certificate.encode() == raw,
                    "Tower certificate is not canonical"
                );
                Ok(certificate)
            })
            .transpose()
    }
    pub fn rotation(&self, key_id: &[u8; 32]) -> Result<Option<CommitteeRotation>> {
        self.get(&rotation_key(key_id))?
            .map(|raw| {
                let rotation = CommitteeRotation::decode(&raw)
                    .map_err(|e| anyhow::anyhow!("Tower rotation: {e}"))?;
                ensure!(rotation.encode() == raw, "Tower rotation is not canonical");
                Ok(rotation)
            })
            .transpose()
    }
}

/// Stage one tower entry in the block being prepared.
pub(crate) fn stage(staged: &mut Settlement, key: &str, value: Vec<u8>) {
    staged.tower.insert(key.as_bytes().to_vec(), value);
}
pub(crate) fn stage_status(staged: &mut Settlement, status: &TowerStatus) -> Result<()> {
    stage(staged, STATUS_KEY, status.encode()?);
    Ok(())
}
pub(crate) fn stage_key_record(staged: &mut Settlement, record: &CommitteeKeyRecord) -> Result<()> {
    stage(staged, KEY_KEY, record.encode()?);
    Ok(())
}

/// Record block `height` for a chain with a tower section: initialise the
/// status and the committee key from the configuration if neither is stored
/// or staged, and, at a multiple of the epoch length, the block's hash.
/// Called once per block, with the block's own hash.
pub(crate) fn record_checkpoint(
    staged: &mut Settlement,
    config: &TowerConfig,
    height: u64,
    hash: [u8; 32],
) -> Result<()> {
    config.validate()?;
    let storage = staged.storage.clone();
    let view = TowerView::new(&storage, staged);
    let status = view.status()?.is_none().then(TowerStatus::initial);
    let key = view
        .key_record()?
        .is_none()
        .then(|| CommitteeKeyRecord::initial(config))
        .transpose()?;
    let checkpoint = height % config.epoch_length == 0;
    ensure!(
        !checkpoint || view.checkpoint_hash(height)?.is_none(),
        "Tower checkpoint already recorded"
    );
    drop(view);
    if let Some(status) = status {
        stage_status(staged, &status)?;
    }
    if let Some(key) = key {
        stage_key_record(staged, &key)?;
    }
    if checkpoint {
        stage(staged, &checkpoint_key(height), hash.to_vec());
    }
    Ok(())
}
