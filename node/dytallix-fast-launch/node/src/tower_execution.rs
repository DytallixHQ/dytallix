//! Tower transactions: checkpoint certificates, committee rotations and
//! certificate conflicts (Towers plan 1, Task 4).
//!
//! Each arrives in the typed outer transport,
//! `{"type": <kind>, "envelope_base64": <canonical base64>}`, with its fixed
//! wire encoding (`dytallix_protocol_types::tower`). CheckTx, the proposal
//! builders and block execution all run `execute`: `admit` checks the rules
//! below in order against the tower state the block has staged so far, and
//! `apply` stages the effect. A rejection is code 1 with the rule as the log;
//! acceptance is code 0. Neither charges gas or writes a receipt.
//!
//! Certificate: `TOWER_INACTIVE`, `TOWER_VERSION`, `TOWER_HEIGHT`,
//! `TOWER_EPOCH_STALE`, `TOWER_BLOCK_HASH`, `TOWER_KEY` (also an epoch before
//! the selected key's first), `TOWER_KEY_EXPIRED`,
//! `TOWER_FROZEN`, `TOWER_SIGNATURE`. Rotation: `TOWER_INACTIVE`,
//! `TOWER_VERSION`, `TOWER_KEY`, `TOWER_ROTATION_KEY_REUSED`,
//! `TOWER_ROTATION_EPOCH`, `TOWER_FROZEN`, `TOWER_SIGNATURE`. Conflict:
//! `TOWER_INACTIVE`, `TOWER_NOT_A_CONFLICT`, `TOWER_FROZEN`.
//!
//! Every committee key has a span, the epochs it certifies (Ruling R12). A
//! rotation opens the new key's span; the certificate that promotes it closes
//! the outgoing key's. A conflict is provable only for an epoch inside its
//! signer's span, at or after the key record's floor epoch, and only while
//! the tower is not frozen (Ruling R27): once governance re-anchors, no key it
//! superseded can freeze the tower again.
//!
//! Each ML-DSA verification counts one signature check against the shared
//! block meter when the chain has one, immediately before it runs. Going over
//! the block's budget refuses the block, as it does for ordinary and recovery
//! work; the proposal builders leave out a tower transaction that would.
//!
//! Before a chain's first block is prepared, its status, key and the initial
//! key's span are not yet stored. A tower section then reads them as the
//! initial values `record_checkpoint` will write, so CheckTx and the proposal builders reach
//! the verdict block execution does.
use crate::ordinary_meter::SharedBlockMeter;
use crate::runtime::governance_store::Rule;
use crate::settlement::Settlement;
use crate::tower_state::{
    certificate_key, close_span, key_for_epoch, open_span, rotation_key, stage, stage_key_record,
    stage_status, CommitteeKeyRecord, TowerConfig, TowerStatus, TowerView,
};
use anyhow::Context;
use dytallix_protocol_types::tower::{
    key_id, CertificateConflict, CheckpointCertificate, CommitteeRotation, TowerWireError,
};

pub const CERTIFICATE_KIND: &str = "checkpoint_certificate";
pub const ROTATION_KIND: &str = "committee_rotation";
pub const CONFLICT_KIND: &str = "certificate_conflict";

pub const TOWER_INACTIVE: &str = "TOWER_INACTIVE";
pub const TOWER_VERSION: &str = "TOWER_VERSION";
pub const TOWER_HEIGHT: &str = "TOWER_HEIGHT";
pub const TOWER_EPOCH_STALE: &str = "TOWER_EPOCH_STALE";
pub const TOWER_BLOCK_HASH: &str = "TOWER_BLOCK_HASH";
pub const TOWER_KEY: &str = "TOWER_KEY";
pub const TOWER_KEY_EXPIRED: &str = "TOWER_KEY_EXPIRED";
pub const TOWER_FROZEN: &str = "TOWER_FROZEN";
pub const TOWER_SIGNATURE: &str = "TOWER_SIGNATURE";
pub const TOWER_ROTATION_EPOCH: &str = "TOWER_ROTATION_EPOCH";
pub const TOWER_NOT_A_CONFLICT: &str = "TOWER_NOT_A_CONFLICT";
pub const TOWER_ROTATION_KEY_REUSED: &str = "TOWER_ROTATION_KEY_REUSED";

/// The only wire version a tower transaction is admitted at.
const VERSION: u8 = 1;

#[derive(Clone, Debug, PartialEq, Eq)]
pub enum TowerTx {
    Certificate(CheckpointCertificate),
    Rotation(CommitteeRotation),
    Conflict(CertificateConflict),
}

impl TowerTx {
    /// The transport kind.
    pub fn kind(&self) -> &'static str {
        match self {
            Self::Certificate(_) => CERTIFICATE_KIND,
            Self::Rotation(_) => ROTATION_KIND,
            Self::Conflict(_) => CONFLICT_KIND,
        }
    }
    /// The most signature checks admission can run.
    pub fn signature_checks(&self) -> u64 {
        match self {
            Self::Conflict(_) => 2,
            _ => 1,
        }
    }
}

/// Decode `bytes`, accepting any version byte so admission can refuse it as
/// `TOWER_VERSION` rather than as a malformed envelope.
fn any_version<T>(
    bytes: &[u8],
    decode: impl Fn(&[u8]) -> Result<T, TowerWireError>,
    set_version: impl Fn(&mut T, u8),
) -> anyhow::Result<T> {
    match decode(bytes) {
        Err(TowerWireError::Version) => {
            let mut normalised = bytes.to_vec();
            normalised[0] = VERSION;
            let mut value = decode(&normalised).map_err(|e| anyhow::anyhow!("{e}"))?;
            set_version(&mut value, bytes[0]);
            Ok(value)
        }
        other => other.map_err(|e| anyhow::anyhow!("{e}")),
    }
}

/// The transaction a transport `kind` carries in `envelope`, its fixed
/// encoding. A certificate or rotation decodes at any version; a conflict's
/// certificates must be version 1.
pub fn decode_tower(kind: &str, envelope: &[u8]) -> anyhow::Result<TowerTx> {
    Ok(match kind {
        CERTIFICATE_KIND => TowerTx::Certificate(any_version(
            envelope,
            CheckpointCertificate::decode,
            |c, v| c.version = v,
        )?),
        ROTATION_KIND => {
            TowerTx::Rotation(any_version(envelope, CommitteeRotation::decode, |r, v| {
                r.version = v
            })?)
        }
        CONFLICT_KIND => TowerTx::Conflict(
            CertificateConflict::decode(envelope).map_err(|e| anyhow::anyhow!("{e}"))?,
        ),
        _ => anyhow::bail!("Unknown tower transaction kind"),
    })
}

/// The stored status, or the initial one before the first block writes it.
pub(crate) fn status_or_initial(view: &TowerView) -> anyhow::Result<TowerStatus> {
    Ok(view.status()?.unwrap_or_else(TowerStatus::initial))
}
/// The stored key record, or the configured initial one before the first
/// block writes it.
pub(crate) fn keys_or_initial(
    view: &TowerView,
    config: &TowerConfig,
) -> anyhow::Result<CommitteeKeyRecord> {
    match view.key_record()? {
        Some(record) => Ok(record),
        None => CommitteeKeyRecord::initial(config),
    }
}

/// Count `checks` signature checks before they run. Over the block's budget
/// the meter faults and the block is refused.
fn count(meter: Option<&mut SharedBlockMeter>, checks: u64) -> anyhow::Result<()> {
    if let Some(meter) = meter {
        meter
            .charge_signatures(checks)
            .map_err(|e| anyhow::anyhow!("Tower signature checks: {e}"))?;
    }
    Ok(())
}

fn verifies(public_key: &[u8], message: &[u8], signature: &[u8]) -> bool {
    dytallix_runtime_crypto::tower::verify(public_key, message, signature).is_ok()
}

macro_rules! refuse {
    ($rule:expr) => {
        return Ok(Err(Rule($rule)))
    };
}

/// Check `tx` against the tower state in `view`. `finalized_height` is the
/// height of the block executing it, minus one (in CheckTx, the last
/// committed height). `Err` is a storage or meter failure; `Ok(Err(rule))`
/// refuses the transaction.
pub(crate) fn admit(
    config: Option<&TowerConfig>,
    chain_id: &str,
    view: &TowerView,
    finalized_height: u64,
    tx: &TowerTx,
    meter: Option<&mut SharedBlockMeter>,
) -> anyhow::Result<Result<(), Rule>> {
    let Some(config) = config else {
        refuse!(TOWER_INACTIVE);
    };
    match tx {
        TowerTx::Certificate(certificate) => {
            admit_certificate(config, chain_id, view, finalized_height, certificate, meter)
        }
        TowerTx::Rotation(rotation) => admit_rotation(config, chain_id, view, rotation, meter),
        TowerTx::Conflict(conflict) => admit_conflict(config, chain_id, view, conflict, meter),
    }
}

fn admit_certificate(
    config: &TowerConfig,
    chain_id: &str,
    view: &TowerView,
    finalized_height: u64,
    c: &CheckpointCertificate,
    meter: Option<&mut SharedBlockMeter>,
) -> anyhow::Result<Result<(), Rule>> {
    if c.version != VERSION {
        refuse!(TOWER_VERSION);
    }
    // The checkpoint must be at least one block below the finalized height.
    if c.epoch.checked_mul(config.epoch_length) != Some(c.height)
        || finalized_height == 0
        || c.height > finalized_height - 1
    {
        refuse!(TOWER_HEIGHT);
    }
    let status = status_or_initial(view)?;
    if status
        .last_certified_epoch
        .is_some_and(|last| c.epoch <= last)
    {
        refuse!(TOWER_EPOCH_STALE);
    }
    if view.checkpoint_hash(c.height)? != Some(c.block_hash) {
        refuse!(TOWER_BLOCK_HASH);
    }
    let keys = keys_or_initial(view, config)?;
    let key = key_for_epoch(&keys, c.epoch);
    if c.key_id != key_id(key) {
        refuse!(TOWER_KEY);
    }
    // Ruling R16: never before the selected key's first epoch. A re-anchored
    // key has no pending record, so `key_for_epoch` picks it for every epoch;
    // this keeps it to the epochs its span covers.
    let effective = match &keys.pending {
        Some((_, from)) if c.epoch >= *from => *from,
        _ => keys.current_effective_epoch,
    };
    if c.epoch < effective {
        refuse!(TOWER_KEY);
    }
    if c.epoch >= effective.saturating_add(config.max_key_age_epochs) {
        refuse!(TOWER_KEY_EXPIRED);
    }
    if status.frozen {
        refuse!(TOWER_FROZEN);
    }
    count(meter, 1)?;
    if !verifies(key, &c.message(chain_id)?, &c.signature) {
        refuse!(TOWER_SIGNATURE);
    }
    Ok(Ok(()))
}

fn admit_rotation(
    config: &TowerConfig,
    chain_id: &str,
    view: &TowerView,
    r: &CommitteeRotation,
    meter: Option<&mut SharedBlockMeter>,
) -> anyhow::Result<Result<(), Rule>> {
    if r.version != VERSION {
        refuse!(TOWER_VERSION);
    }
    let keys = keys_or_initial(view, config)?;
    if r.signer_key_id != key_id(&keys.current) {
        refuse!(TOWER_KEY);
    }
    // Ruling R11: a key is used once. The current and pending keys, and every
    // key that has had a span, are refused.
    let new_id = key_id(&r.new_key);
    if r.new_key == keys.current
        || keys.pending.as_ref().is_some_and(|(k, _)| *k == r.new_key)
        || view.span_or_initial(config, &new_id)?.is_some()
    {
        refuse!(TOWER_ROTATION_KEY_REUSED);
    }
    // Ruling R1: never at or before an epoch already certified or the current
    // key's first epoch, and one pending key at a time. Ruling R11: no later
    // than the current key's last epoch plus one, so a rotation cannot defer
    // the key's expiry.
    let status = status_or_initial(view)?;
    let floor = status
        .last_certified_epoch
        .unwrap_or(0)
        .max(keys.current_effective_epoch);
    let ceiling = keys
        .current_effective_epoch
        .saturating_add(config.max_key_age_epochs);
    if r.effective_epoch <= floor || r.effective_epoch > ceiling || keys.pending.is_some() {
        refuse!(TOWER_ROTATION_EPOCH);
    }
    if status.frozen {
        refuse!(TOWER_FROZEN);
    }
    count(meter, 1)?;
    if !verifies(&keys.current, &r.message(chain_id)?, &r.signature) {
        refuse!(TOWER_SIGNATURE);
    }
    Ok(Ok(()))
}

fn admit_conflict(
    config: &TowerConfig,
    chain_id: &str,
    view: &TowerView,
    conflict: &CertificateConflict,
    meter: Option<&mut SharedBlockMeter>,
) -> anyhow::Result<Result<(), Rule>> {
    let (first, second) = (&conflict.first, &conflict.second);
    if first.epoch != second.epoch
        || first.key_id != second.key_id
        || first.block_hash == second.block_hash
    {
        refuse!(TOWER_NOT_A_CONFLICT);
    }
    // Ruling R27: already frozen, the evidence changes nothing; below the
    // floor, it is about a key a re-anchor has already replaced. Neither
    // costs a signature check.
    if status_or_initial(view)?.frozen {
        refuse!(TOWER_FROZEN);
    }
    let keys = keys_or_initial(view, config)?;
    if first.epoch < keys.floor_epoch {
        refuse!(TOWER_NOT_A_CONFLICT);
    }
    // Ruling R12: the signer's span decides. The epoch must be one the key
    // certified or could certify.
    if !view
        .span_or_initial(config, &first.key_id)?
        .is_some_and(|span| span.covers(first.epoch))
    {
        refuse!(TOWER_NOT_A_CONFLICT);
    }
    // The key's bytes: the current or pending key, a rotation's new key, a
    // re-anchored key (Ruling R29), or the configured initial key once it has
    // been rotated away.
    let initial = config.initial_key()?;
    let key = if key_id(&keys.current) == first.key_id {
        Some(keys.current)
    } else if let Some((pending, _)) = keys.pending.filter(|(k, _)| key_id(k) == first.key_id) {
        Some(pending)
    } else if let Some(rotation) = view.rotation(&first.key_id)? {
        Some(rotation.new_key)
    } else if let Some(anchored) = view.anchor(&first.key_id)? {
        Some(anchored)
    } else {
        (key_id(&initial) == first.key_id).then_some(initial)
    };
    let Some(key) = key else {
        refuse!(TOWER_NOT_A_CONFLICT);
    };
    count(meter, 2)?;
    if !verifies(&key, &first.message(chain_id)?, &first.signature)
        || !verifies(&key, &second.message(chain_id)?, &second.signature)
    {
        refuse!(TOWER_NOT_A_CONFLICT);
    }
    Ok(Ok(()))
}

/// Stage the effect of `tx`, which `admit` accepted against `view`.
pub(crate) fn apply(
    staged: &mut Settlement,
    config: &TowerConfig,
    view: &TowerView,
    tx: &TowerTx,
) -> anyhow::Result<()> {
    let mut status = status_or_initial(view)?;
    // Before block 1, stage the initial key's span with the initial records,
    // as `record_checkpoint` will.
    if view.key_record()?.is_none() {
        open_span(
            staged,
            &key_id(&config.initial_key()?),
            config.initial_effective_epoch,
        )?;
    }
    let mut keys = keys_or_initial(view, config)?;
    match tx {
        TowerTx::Certificate(c) => {
            stage(staged, &certificate_key(c.epoch), c.encode());
            status.certified_height = c.height;
            status.last_certified_epoch = Some(c.epoch);
            // The first certificate the pending key signs makes it current.
            if let Some((pending, from)) = keys.pending.take() {
                if c.epoch >= from {
                    close_span(staged, config, &key_id(&keys.current), from)?;
                    keys.current = pending;
                    keys.current_effective_epoch = from;
                } else {
                    keys.pending = Some((pending, from));
                }
            }
        }
        TowerTx::Rotation(r) => {
            let new_id = key_id(&r.new_key);
            stage(staged, &rotation_key(&new_id), r.encode());
            open_span(staged, &new_id, r.effective_epoch)?;
            keys.pending = Some((r.new_key.clone(), r.effective_epoch));
        }
        TowerTx::Conflict(_) => status.frozen = true,
    }
    stage_status(staged, &status)?;
    stage_key_record(staged, &keys)
}

/// Admit `tx` in the block at `height` and, if accepted, stage its effect.
/// The view is built here, from what `staged` holds now, so a transaction
/// sees every earlier one in its block.
pub(crate) fn execute(
    config: Option<&TowerConfig>,
    chain_id: &str,
    staged: &mut Settlement,
    height: u64,
    tx: &TowerTx,
    meter: Option<&mut SharedBlockMeter>,
) -> anyhow::Result<Result<(), Rule>> {
    let finalized = height
        .checked_sub(1)
        .context("Tower block height is zero")?;
    let storage = staged.storage.clone();
    let view = TowerView::new(&storage, staged);
    if let Err(rule) = admit(config, chain_id, &view, finalized, tx, meter)? {
        return Ok(Err(rule));
    }
    let config = config.context("Admitted tower transaction without a tower section")?;
    apply(staged, config, &view, tx)?;
    Ok(Ok(()))
}
