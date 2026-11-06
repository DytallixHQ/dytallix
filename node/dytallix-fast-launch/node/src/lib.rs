// Feature unification must never add legacy routes or alternate crypto backends
// to the selected consensus application without a compile-time failure.

pub mod addr; // address derivation
// The profiles this build runs (production activation v1, A1).
pub mod build_profile;

// A production build carries no test or qualification-only code.
#[cfg(all(feature = "production", any(feature = "test-snapshot-verifier", feature = "helper-qualification")))]
compile_error!("A production build cannot include test or qualification-only features");
pub mod crypto; // new crypto module
pub mod genesis;
pub mod emergency_freeze;
pub mod emergency_verifier;
pub mod upgrade;
pub mod runtime;
pub mod state;
pub mod storage;
pub mod util;

mod settlement;

mod block_lifecycle;

pub mod supply;
// Fixed classes for a stopped application (E04 gap 15).
pub mod failure_class;

pub mod consensus_settlement;

pub mod recovery_fees;
pub mod recovery_store;
pub(crate) mod state_tree;
pub mod snapshot;
pub mod app_metrics;

pub mod ordinary_authority;
pub mod ordinary_transport;
pub(crate) mod governance_actions;
pub(crate) mod governance_execution;
pub(crate) mod governance_v3_meter;
pub(crate) mod governance_v3_reservations;

pub mod ordinary_fee_settlement;
pub mod ordinary_meter;
pub mod ordinary_reservations;

pub mod ordinary_state;

pub mod ordinary_logical;

pub mod ordinary_validator;

pub mod ordinary_execution;

pub(crate) mod ordinary_admission;

pub mod root_genesis;

pub mod runtime_candidate;
pub mod runtime_candidate_v2;

pub mod kit_replacement;
pub mod release_handover;
pub mod root_authority;
pub mod tower_state;
pub mod tower_execution;

// Deterministic genesis builder (E05-d), rehearsal only.
pub mod genesis_build;
pub mod control_request;
