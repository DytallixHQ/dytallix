//! Governance action classes (T6, P01 27 September 2026): parameter change
//! and validator registry, and the tower's committee re-anchor (Towers plan
//! 1). Upgrades stay root-signed; treasury spending is POST MAINNET.
//!
//! An action is checked when proposed and again when it executes. At
//! execution it applies to a copy of the block state, which must still pass
//! the lifecycle and fee-profile checks; otherwise it fails execution and the
//! deposits are refunded. A change takes effect at its execution height,
//! before that block's transactions.
use crate::{
    ordinary_state::OrdinaryState,
    recovery_fees::RecoveryBook,
    runtime::{
        governance_candidate::{
            GovernanceCandidateConfig, CLASS_COMMITTEE, CLASS_PARAMETER_CHANGE,
            CLASS_VALIDATOR_REGISTRY,
        },
        governance_store::{GovernedParameters, Proposal, Rule},
    },
    settlement::Settlement,
    tower_execution::{keys_or_initial, status_or_initial},
    tower_state::{
        anchor_key, close_span, open_span, stage, stage_key_record, stage_status, TowerConfig,
        TowerView,
    },
};
use bincode::Options;
use dytallix_protocol_types::{
    ordinary_fees::FeeProfile,
    ordinary_fees_v3::FeeProfileV3,
    tower::{key_id, PUBLIC_KEY_BYTES},
};
use serde::{Deserialize, Serialize};

// One definition for clients and the chain; `encode` below is the chain's rule.
pub use dytallix_protocol_types::governance_action::{
    CommitteeChange, FeeValues, ParameterChange, RegistryChange,
};

fn options() -> impl Options {
    bincode::DefaultOptions::new()
        .with_fixint_encoding()
        .reject_trailing_bytes()
}
/// Canonical action bytes for a client building a proposal.
pub fn encode<T: Serialize>(value: &T) -> anyhow::Result<Vec<u8>> {
    Ok(options().serialize(value)?)
}
fn decode<T: Serialize + for<'de> Deserialize<'de>>(bytes: &[u8]) -> Result<T, Rule> {
    let value: T = options()
        .with_limit(bytes.len() as u64)
        .deserialize(bytes)
        .map_err(|_| Rule("GOVERNANCE_ACTION_MALFORMED"))?;
    if encode(&value).ok().as_deref() != Some(bytes) {
        return Err(Rule("GOVERNANCE_ACTION_MALFORMED"));
    }
    Ok(value)
}

/// The governed values a fee profile carries now (E05-a: genesis values
/// must sit inside their governance bounds).
pub(crate) fn fee_values(profile: &FeeProfileV3) -> FeeValues {
    let base = &profile.base;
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
        governance_action_costs: profile.governance_action_costs,
        account_creation_fee_udrt: base.account_creation_fee_udrt,
    }
}

/// The reference basic Send whose fee the governed range bounds (P01, 30
/// September 2026): one ML-DSA-65 signature and one Send between existing
/// accounts, at fixed sizes measured from a real Send
/// (`the_reference_send_has_a_real_sends_sizes`). A chain ID of another
/// length moves a real Send by a few wire bytes; the reference stays fixed.
pub(crate) const REFERENCE_SEND_WIRE_BYTES: u64 = 5_565;
pub(crate) const REFERENCE_SEND_READ_BYTES: u64 = 5_536;
pub(crate) const REFERENCE_SEND_WRITE_BYTES: u64 = 486;
const REFERENCE_SEND_ALGORITHM: &str = "mldsa65";
/// The Send action's cost slot (`ordinary_meter::action_tag`).
const SEND_ACTION: usize = 0;

/// What the reference basic Send pays under `values`, in uDRT: its gas, at
/// least the chain's minimum gas, times the gas price, as the ordinary fee
/// settlement charges. None when the values price no ML-DSA-65 signature or
/// overflow.
pub(crate) fn reference_send_fee(values: &FeeValues, minimum_gas: u64) -> Option<u128> {
    let gas = [
        values.transaction_overhead,
        values.receipt_metadata_cost,
        *values.signature_costs.get(REFERENCE_SEND_ALGORITHM)?,
        values.action_costs[SEND_ACTION],
        REFERENCE_SEND_WIRE_BYTES.checked_mul(values.wire_byte_cost)?,
        REFERENCE_SEND_READ_BYTES.checked_mul(values.read_byte_cost)?,
        REFERENCE_SEND_WRITE_BYTES.checked_mul(values.write_byte_cost)?,
    ]
    .into_iter()
    .try_fold(0u64, u64::checked_add)?;
    u128::from(gas.max(minimum_gas)).checked_mul(u128::from(values.gas_price))
}

/// True when the reference basic Send's fee under `values` sits inside the
/// genesis bound (P01, 30 September and 2 October 2026).
pub(crate) fn reference_send_in_bounds(
    bounds: &crate::runtime::governance_candidate::ParameterBounds,
    values: &FeeValues,
    minimum_gas: u64,
) -> bool {
    reference_send_fee(values, minimum_gas)
        .is_some_and(|fee| bounds.reference_send_fee_udrt.contains(fee))
}

pub(crate) fn costs(values: &FeeValues) -> impl Iterator<Item = u64> + '_ {
    [
        values.transaction_overhead,
        values.receipt_metadata_cost,
        values.wire_byte_cost,
        values.read_byte_cost,
        values.write_byte_cost,
    ]
    .into_iter()
    .chain(values.action_costs)
    .chain(values.signature_costs.values().copied())
    .chain(values.validator_proof_costs.values().copied())
    .chain(values.governance_action_costs)
}

/// Checks that need no chain state: enabled class, byte bound, canonical
/// encoding and genesis bounds, including the reference basic Send's fee.
pub(crate) fn validate_proposal(
    candidate: &GovernanceCandidateConfig,
    class: u16,
    data: &[u8],
) -> Result<(), Rule> {
    let limit = candidate
        .class(class)
        .ok_or(Rule("GOVERNANCE_CLASS_NOT_ENABLED"))?;
    if data.len() > limit.max_data_bytes as usize {
        return Err(Rule("GOVERNANCE_ACTION_TOO_LARGE"));
    }
    let bounds = &candidate.parameter_bounds;
    match class {
        CLASS_PARAMETER_CHANGE => match decode::<ParameterChange>(data)? {
            ParameterChange::Fees(values) => {
                if !bounds.gas_price.contains(values.gas_price)
                    || !bounds
                        .account_creation_fee_udrt
                        .contains(values.account_creation_fee_udrt)
                    || !costs(&values).all(|cost| bounds.resource_cost.contains(cost))
                {
                    return Err(Rule("GOVERNANCE_PARAMETER_OUT_OF_BOUNDS"));
                }
                // The chain's minimum gas is not governed, so the genesis
                // value prices every proposal.
                if !reference_send_in_bounds(bounds, &values, candidate.fee_profile.base.minimum_gas) {
                    return Err(Rule("GOVERNANCE_REFERENCE_SEND_FEE_OUT_OF_BOUNDS"));
                }
            }
            ParameterChange::MinSelfBond(value) => {
                if !bounds.min_self_bond.contains(value) {
                    return Err(Rule("GOVERNANCE_PARAMETER_OUT_OF_BOUNDS"));
                }
            }
            ParameterChange::MaxActive(value) => {
                if !bounds.max_active.contains(value) {
                    return Err(Rule("GOVERNANCE_PARAMETER_OUT_OF_BOUNDS"));
                }
            }
        },
        CLASS_VALIDATOR_REGISTRY => {
            decode::<RegistryChange>(data)?;
        }
        CLASS_COMMITTEE => match decode::<CommitteeChange>(data)? {
            CommitteeChange::SetCommitteeKey { public_key, .. } => {
                if public_key.len() != PUBLIC_KEY_BYTES {
                    return Err(Rule("GOVERNANCE_TOWER_KEY"));
                }
            }
        },
        _ => return Err(Rule("GOVERNANCE_CLASS_NOT_ENABLED")),
    }
    Ok(())
}

/// Class 3: make `public_key` the committee key from `effective_epoch` on,
/// whatever the current and pending keys are, and lift a conflict freeze
/// (Rulings R14 and R15). It writes only `staged.tower`, never `lifecycle`.
///
/// Refused with `GOVERNANCE_TOWER_INACTIVE` on a chain without a tower
/// section, `GOVERNANCE_TOWER_EPOCH` unless `effective_epoch` is at least the
/// current key's first epoch and the epoch after the last certified one, and
/// `GOVERNANCE_TOWER_KEY_REUSED` when the key is the current or pending key or
/// has had a span. A refusal stages nothing. The records are read as the
/// tower's first block will write them when it has not run yet (Ruling R9).
///
/// On success (Rulings R27–R29) the floor is the first epoch the outgoing
/// keys did not certify: the later of the current key's first epoch and the
/// epoch after the last certified one. The current key's span closes at the
/// floor, a pending key's at its own first epoch (it never certified), and
/// the new key's span opens at `effective_epoch`. The key record's floor
/// epoch becomes the floor, so no conflict below it is admitted, and the new
/// key's bytes are stored by id. The new key is current with no pending key
/// and the chain is unfrozen. Certification is untouched.
pub(crate) fn set_committee_key(
    tower: Option<&TowerConfig>,
    staged: &mut Settlement,
    public_key: &[u8],
    effective_epoch: u64,
) -> anyhow::Result<Result<(), Rule>> {
    let Some(config) = tower else {
        return Ok(Err(Rule("GOVERNANCE_TOWER_INACTIVE")));
    };
    let storage = staged.storage.clone();
    let view = TowerView::new(&storage, staged);
    let mut status = status_or_initial(&view)?;
    let mut keys = keys_or_initial(&view, config)?;
    let uninitialised = view.key_record()?.is_none();
    // The next epoch after the last certified one; none left at u64::MAX.
    let next_epoch = match status.last_certified_epoch {
        None => Some(0),
        Some(last) => last.checked_add(1),
    };
    let Some(floor) = next_epoch.map(|next| next.max(keys.current_effective_epoch)) else {
        return Ok(Err(Rule("GOVERNANCE_TOWER_EPOCH")));
    };
    if effective_epoch < floor {
        return Ok(Err(Rule("GOVERNANCE_TOWER_EPOCH")));
    }
    let new_id = key_id(public_key);
    if public_key == keys.current.as_slice()
        || keys
            .pending
            .as_ref()
            .is_some_and(|(pending, _)| pending.as_slice() == public_key)
        || view.span_or_initial(config, &new_id)?.is_some()
    {
        return Ok(Err(Rule("GOVERNANCE_TOWER_KEY_REUSED")));
    }
    drop(view);
    // Before block 1, stage the initial key's span with the initial records,
    // as `record_checkpoint` will, so it can be closed.
    if uninitialised {
        open_span(
            staged,
            &key_id(&config.initial_key()?),
            config.initial_effective_epoch,
        )?;
    }
    close_span(staged, config, &key_id(&keys.current), floor)?;
    if let Some((pending, from)) = keys.pending.take() {
        close_span(staged, config, &key_id(&pending), from)?;
    }
    open_span(staged, &new_id, effective_epoch)?;
    stage(staged, &anchor_key(&new_id), public_key.to_vec());
    keys.current = public_key.to_vec();
    keys.current_effective_epoch = effective_epoch;
    keys.floor_epoch = floor;
    status.frozen = false;
    stage_status(staged, &status)?;
    stage_key_record(staged, &keys)?;
    Ok(Ok(()))
}

fn with_fees(base: &FeeProfile, values: &FeeValues, height: u64) -> Result<FeeProfile, Rule> {
    let mut next = base.clone();
    if values
        .signature_costs
        .keys()
        .ne(base.signature_costs.keys())
        || values
            .validator_proof_costs
            .keys()
            .ne(base.validator_proof_costs.keys())
    {
        return Err(Rule("GOVERNANCE_FEE_ALGORITHMS_DIFFER"));
    }
    next.version = base
        .version
        .checked_add(1)
        .ok_or(Rule("GOVERNANCE_FEE_VERSION"))?;
    next.activation_height = height;
    next.gas_price = values.gas_price;
    next.transaction_overhead = values.transaction_overhead;
    next.receipt_metadata_cost = values.receipt_metadata_cost;
    next.wire_byte_cost = values.wire_byte_cost;
    next.read_byte_cost = values.read_byte_cost;
    next.write_byte_cost = values.write_byte_cost;
    next.action_costs = values.action_costs;
    next.signature_costs = values.signature_costs.clone();
    next.validator_proof_costs = values.validator_proof_costs.clone();
    next.account_creation_fee_udrt = values.account_creation_fee_udrt;
    next.validate()
        .map_err(|_| Rule("GOVERNANCE_FEE_PROFILE_INVALID"))?;
    Ok(next)
}

/// The v3 profile in force: the governed one, or the configured candidate's.
pub(crate) fn governance_fee<'a>(
    candidate: &'a GovernanceCandidateConfig,
    parameters: &'a GovernedParameters,
) -> &'a FeeProfileV3 {
    parameters
        .governance_fee
        .as_ref()
        .unwrap_or(&candidate.fee_profile)
}

/// Execute a due proposal on `settlement` and `ordinary`. `Ok(Err(rule))` is a
/// failed execution; the caller discards both copies and refunds.
pub(crate) fn execute(
    proposal: &Proposal,
    settlement: &mut Settlement,
    ordinary: &mut OrdinaryState,
    book: &RecoveryBook,
    candidate: &GovernanceCandidateConfig,
    tower: Option<&TowerConfig>,
    height: u64,
) -> anyhow::Result<Result<(), Rule>> {
    if let Err(rule) = validate_proposal(candidate, proposal.action_class, &proposal.action_data) {
        return Ok(Err(rule));
    }
    // The tower's records are outside the lifecycle and the governed
    // parameters, so a re-anchor needs neither.
    if proposal.action_class == CLASS_COMMITTEE {
        return match decode::<CommitteeChange>(&proposal.action_data) {
            Err(rule) => Ok(Err(rule)),
            Ok(CommitteeChange::SetCommitteeKey {
                public_key,
                effective_epoch,
            }) => set_committee_key(tower, settlement, &public_key, effective_epoch),
        };
    }
    let mut parameters = settlement
        .governance
        .as_ref()
        .ok_or_else(|| anyhow::anyhow!("Governance state is not staged"))?
        .parameters()
        .clone();
    let rewards = settlement
        .rewards
        .clone()
        .ok_or_else(|| anyhow::anyhow!("Governance requires reward state"))?;
    let mut lifecycle = settlement
        .validators
        .clone()
        .ok_or_else(|| anyhow::anyhow!("Governance requires validator lifecycle"))?;
    let mut lifecycle_changed = false;
    match proposal.action_class {
        CLASS_PARAMETER_CHANGE => match decode::<ParameterChange>(&proposal.action_data) {
            Err(rule) => return Ok(Err(rule)),
            Ok(ParameterChange::Fees(values)) => {
                let base = match with_fees(&ordinary.config.fee_profile, &values, height) {
                    Ok(profile) => profile,
                    Err(rule) => return Ok(Err(rule)),
                };
                let current = governance_fee(candidate, &parameters).clone();
                let v3 = FeeProfileV3 {
                    base: base.clone(),
                    version: current.version.checked_add(1).ok_or_else(|| {
                        anyhow::anyhow!("Governance fee profile version overflow")
                    })?,
                    activation_height: height,
                    max_governance_action_bytes: current.max_governance_action_bytes,
                    governance_action_costs: values.governance_action_costs,
                };
                if v3.validate().is_err() {
                    return Ok(Err(Rule("GOVERNANCE_FEE_PROFILE_INVALID")));
                }
                ordinary.config.fee_profile = base.clone();
                parameters.ordinary_fee = Some(base);
                parameters.governance_fee = Some(v3);
            }
            Ok(ParameterChange::MinSelfBond(value)) => {
                lifecycle.config.min_self_bond = value;
                parameters.min_self_bond = Some(value);
                lifecycle_changed = true;
            }
            Ok(ParameterChange::MaxActive(value)) => {
                let Ok(value) = usize::try_from(value) else {
                    return Ok(Err(Rule("GOVERNANCE_PARAMETER_OUT_OF_BOUNDS")));
                };
                lifecycle.config.max_active = value;
                parameters.max_active = Some(value as u64);
                lifecycle_changed = true;
            }
        },
        CLASS_VALIDATOR_REGISTRY => {
            let operators = &mut lifecycle.config.approved_operators;
            let change = match decode::<RegistryChange>(&proposal.action_data) {
                Ok(change) => change,
                Err(rule) => return Ok(Err(rule)),
            };
            match change {
                RegistryChange::Add {
                    validator_id,
                    owner,
                } => {
                    if operators.contains_key(&validator_id) {
                        return Ok(Err(Rule("GOVERNANCE_OPERATOR_EXISTS")));
                    }
                    // An operator owner must hold a registered account.
                    if book.account_by_address(&owner)?.is_none() {
                        return Ok(Err(Rule("GOVERNANCE_OPERATOR_UNREGISTERED")));
                    }
                    operators.insert(validator_id, owner);
                }
                RegistryChange::Remove { validator_id } => {
                    if operators.remove(&validator_id).is_none() {
                        return Ok(Err(Rule("GOVERNANCE_OPERATOR_UNKNOWN")));
                    }
                    if lifecycle_references(&lifecycle, &validator_id) {
                        return Ok(Err(Rule("GOVERNANCE_OPERATOR_IN_USE")));
                    }
                }
            }
            parameters.approved_operators = Some(lifecycle.config.approved_operators.clone());
            lifecycle_changed = true;
        }
        _ => return Ok(Err(Rule("GOVERNANCE_CLASS_NOT_ENABLED"))),
    }
    if lifecycle_changed {
        // The changed configuration must still describe the current state.
        let valid = lifecycle.config.validate().is_ok()
            && lifecycle.config.max_active <= rewards.config.max_validators
            && lifecycle.validate().is_ok()
            && lifecycle.validate_rewards(&rewards).is_ok()
            && settlement
                .penalties
                .as_ref()
                .is_none_or(|penalties| penalties.validate(&lifecycle).is_ok());
        if !valid {
            return Ok(Err(Rule("GOVERNANCE_PARAMETER_INCONSISTENT")));
        }
        settlement.validators = Some(lifecycle);
    }
    settlement
        .governance
        .as_mut()
        .expect("governance staged")
        .set_parameters(parameters);
    Ok(Ok(()))
}

/// True while any retained lifecycle record names `validator_id`.
fn lifecycle_references(
    lifecycle: &crate::runtime::validator_lifecycle::LifecycleState,
    validator_id: &str,
) -> bool {
    lifecycle.effective.validators.contains_key(validator_id)
        || lifecycle
            .effective
            .positions
            .values()
            .any(|positions| positions.contains_key(validator_id))
        || lifecycle.schedules.values().any(|change| {
            change.view.validators.contains_key(validator_id)
                || change.additions.iter().any(|a| a.validator == validator_id)
                || change.removals.iter().any(|r| r.validator == validator_id)
        })
        || lifecycle
            .unbonding
            .values()
            .any(|entry| entry.validator == validator_id)
        || lifecycle.history.base.validators.contains_key(validator_id)
        || lifecycle
            .history
            .changes
            .values()
            .any(|change| change.identities.contains_key(validator_id))
}

/// Genesis configuration with the governed values in place.
pub(crate) fn effective_lifecycle(
    genesis: &crate::runtime::validator_lifecycle::LifecycleConfig,
    parameters: &GovernedParameters,
) -> anyhow::Result<crate::runtime::validator_lifecycle::LifecycleConfig> {
    let mut config = genesis.clone();
    if let Some(value) = parameters.min_self_bond {
        config.min_self_bond = value;
    }
    if let Some(value) = parameters.max_active {
        config.max_active = usize::try_from(value)?;
    }
    if let Some(operators) = &parameters.approved_operators {
        config.approved_operators = operators.clone();
    }
    Ok(config)
}
pub(crate) fn effective_ordinary(
    genesis: &crate::ordinary_state::OrdinaryConfig,
    parameters: &GovernedParameters,
) -> crate::ordinary_state::OrdinaryConfig {
    let mut config = genesis.clone();
    if let Some(profile) = &parameters.ordinary_fee {
        config.fee_profile = profile.clone();
    }
    config
}

#[cfg(test)]
#[path = "governance_actions_tests.rs"]
mod tests;
