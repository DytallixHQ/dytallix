//! Governance action data (T6, P01 27 September 2026): the bytes a proposal
//! of the parameter-change or validator-registry class carries. The chain
//! decodes them with bincode 1 (fixed-width little-endian integers, no
//! trailing bytes) and refuses any other encoding. `action_data` shares no
//! code with bincode; the node's tests check that both agree.
use serde::{Deserialize, Serialize};
use std::collections::BTreeMap;

pub const CLASS_PARAMETER_CHANGE: u16 = 1;
pub const CLASS_VALIDATOR_REGISTRY: u16 = 2;
/// Re-anchor of the checkpoint tower's committee key (Towers plan 1).
pub const CLASS_COMMITTEE: u16 = 3;

/// The fee values governance may set (gas price, per-resource costs and the
/// account creation fee). Every other profile field stays unchanged.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct FeeValues {
    pub gas_price: u64,
    pub transaction_overhead: u64,
    pub receipt_metadata_cost: u64,
    pub wire_byte_cost: u64,
    pub read_byte_cost: u64,
    pub write_byte_cost: u64,
    pub action_costs: [u64; 12],
    pub signature_costs: BTreeMap<String, u64>,
    pub validator_proof_costs: BTreeMap<String, u64>,
    pub governance_action_costs: [u64; 3],
    pub account_creation_fee_udrt: u128,
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub enum ParameterChange {
    Fees(FeeValues),
    MinSelfBond(u128),
    MaxActive(u64),
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub enum RegistryChange {
    /// Approve an operator: validator ID and its owner's native address.
    Add { validator_id: String, owner: String },
    /// Withdraw an approval that no retained validator record uses.
    Remove { validator_id: String },
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub enum CommitteeChange {
    /// Replace the committee key, from `effective_epoch` on, whatever the
    /// current and pending keys are, and lift a conflict freeze. The key is
    /// an ML-DSA-65 public key (1,952 bytes); the chain checks its length.
    SetCommitteeKey {
        public_key: Vec<u8>,
        effective_epoch: u64,
    },
}

#[derive(Default)]
struct Out(Vec<u8>);
impl Out {
    fn u32(&mut self, value: u32) {
        self.0.extend(value.to_le_bytes());
    }
    fn u64(&mut self, value: u64) {
        self.0.extend(value.to_le_bytes());
    }
    fn u128(&mut self, value: u128) {
        self.0.extend(value.to_le_bytes());
    }
    fn bytes(&mut self, value: &[u8]) {
        self.u64(value.len() as u64);
        self.0.extend(value);
    }
    fn text(&mut self, value: &str) {
        self.u64(value.len() as u64);
        self.0.extend(value.as_bytes());
    }
    fn costs(&mut self, costs: &BTreeMap<String, u64>) {
        self.u64(costs.len() as u64);
        for (name, cost) in costs {
            self.text(name);
            self.u64(*cost);
        }
    }
}

impl ParameterChange {
    /// Canonical action data for a `CLASS_PARAMETER_CHANGE` proposal.
    pub fn action_data(&self) -> Vec<u8> {
        let mut out = Out::default();
        match self {
            Self::Fees(values) => {
                out.u32(0);
                for cost in [
                    values.gas_price,
                    values.transaction_overhead,
                    values.receipt_metadata_cost,
                    values.wire_byte_cost,
                    values.read_byte_cost,
                    values.write_byte_cost,
                ]
                .into_iter()
                .chain(values.action_costs)
                {
                    out.u64(cost);
                }
                out.costs(&values.signature_costs);
                out.costs(&values.validator_proof_costs);
                for cost in values.governance_action_costs {
                    out.u64(cost);
                }
                out.u128(values.account_creation_fee_udrt);
            }
            Self::MinSelfBond(value) => {
                out.u32(1);
                out.u128(*value);
            }
            Self::MaxActive(value) => {
                out.u32(2);
                out.u64(*value);
            }
        }
        out.0
    }
}

impl RegistryChange {
    /// Canonical action data for a `CLASS_VALIDATOR_REGISTRY` proposal.
    pub fn action_data(&self) -> Vec<u8> {
        let mut out = Out::default();
        match self {
            Self::Add {
                validator_id,
                owner,
            } => {
                out.u32(0);
                out.text(validator_id);
                out.text(owner);
            }
            Self::Remove { validator_id } => {
                out.u32(1);
                out.text(validator_id);
            }
        }
        out.0
    }
}

impl CommitteeChange {
    /// Canonical action data for a `CLASS_COMMITTEE` proposal.
    pub fn action_data(&self) -> Vec<u8> {
        let mut out = Out::default();
        match self {
            Self::SetCommitteeKey {
                public_key,
                effective_epoch,
            } => {
                out.u32(0);
                out.bytes(public_key);
                out.u64(*effective_epoch);
            }
        }
        out.0
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn small_changes_have_fixed_bytes() {
        assert_eq!(
            ParameterChange::MaxActive(16).action_data(),
            [&[2, 0, 0, 0][..], &16u64.to_le_bytes()].concat()
        );
        assert_eq!(
            RegistryChange::Remove {
                validator_id: "v1".into()
            }
            .action_data(),
            [&[1, 0, 0, 0][..], &2u64.to_le_bytes(), b"v1"].concat()
        );
    }

    fn unhex(text: &str) -> Vec<u8> {
        (0..text.len())
            .step_by(2)
            .map(|i| u8::from_str_radix(&text[i..i + 2], 16).unwrap())
            .collect()
    }

    /// Classes 1 and 2 keep their bytes (Task 5 appends class 3 and changes
    /// nothing else). These were captured before class 3 existed.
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
            signature_costs: BTreeMap::from([("mldsa65".to_string(), 9)]),
            validator_proof_costs: BTreeMap::from([("mldsa65".to_string(), 10)]),
            governance_action_costs: [13, 14, 15],
            account_creation_fee_udrt: 1000,
        };
        assert_eq!((CLASS_PARAMETER_CHANGE, CLASS_VALIDATOR_REGISTRY), (1, 2));
        for (change, hex) in [
            (ParameterChange::Fees(fees), FEES_HEX),
            (ParameterChange::MinSelfBond(1), "0100000001000000000000000000000000000000"),
            (ParameterChange::MaxActive(16), "020000001000000000000000"),
        ] {
            assert_eq!(change.action_data(), unhex(hex), "{change:?}");
        }
        for (change, hex) in [
            (
                RegistryChange::Add {
                    validator_id: "v1".into(),
                    owner: "o".into(),
                },
                "000000000200000000000000763101000000000000006f",
            ),
            (
                RegistryChange::Remove {
                    validator_id: "v1".into(),
                },
                "0100000002000000000000007631",
            ),
        ] {
            assert_eq!(change.action_data(), unhex(hex), "{change:?}");
        }
    }

    const FEES_HEX: &str = "000000000200000000000000030000000000000004000000000000000500000000000000060000000000000007000000000000000100000000000000020000000000000003000000000000000400000000000000050000000000000006000000000000000700000000000000080000000000000009000000000000000a000000000000000b000000000000000c00000000000000010000000000000007000000000000006d6c64736136350900000000000000010000000000000007000000000000006d6c64736136350a000000000000000d000000000000000e000000000000000f00000000000000e8030000000000000000000000000000";

    #[test]
    fn committee_change_has_fixed_bytes() {
        assert_eq!(CLASS_COMMITTEE, 3);
        assert_eq!(
            CommitteeChange::SetCommitteeKey {
                public_key: vec![0xab, 0xcd],
                effective_epoch: 9,
            }
            .action_data(),
            [
                &[0, 0, 0, 0][..],
                &2u64.to_le_bytes(),
                &[0xab, 0xcd],
                &9u64.to_le_bytes()
            ]
            .concat()
        );
    }
}
