//! STATE-001: the key-space inventory (`docs/architecture/state-keyspace-v1.json`)
//! must name every key a node writes, and say whether it is in the state tree.
//! `assert_keyspace` walks a whole database; the chain tests that cover each
//! module call it after their last commit.

use super::*;
use rocksdb::IteratorMode;

const INVENTORY: &str = include_str!("../../../docs/architecture/state-keyspace-v1.json");

struct Family {
    pattern: String,
    literal: Vec<u8>,
    exact: bool,
    committed: bool,
}

fn families() -> Vec<Family> {
    let doc: serde_json::Value = serde_json::from_str(INVENTORY).unwrap();
    assert_eq!(doc["schema"], "dytallix.state-keyspace.v1");
    doc["families"]
        .as_array()
        .unwrap()
        .iter()
        .map(|f| {
            let pattern = f["pattern"].as_str().unwrap().to_string();
            let literal = pattern.split('{').next().unwrap().as_bytes().to_vec();
            let tree = f["tree"].as_str().unwrap();
            assert!(
                tree == "committed" || tree == "local",
                "{pattern}: tree {tree}"
            );
            Family {
                exact: !pattern.contains('{'),
                committed: tree == "committed",
                literal,
                pattern,
            }
        })
        .collect()
}

/// The family a key belongs to: the longest matching literal.
fn family_of<'a>(families: &'a [Family], key: &[u8]) -> Option<&'a Family> {
    families
        .iter()
        .filter(|f| {
            if f.exact {
                key == f.literal.as_slice()
            } else {
                key.starts_with(&f.literal)
            }
        })
        .max_by_key(|f| f.literal.len())
}

/// Every key in the database is in the inventory, under the tree the
/// commitment actually gives it. Returns the patterns seen.
pub(crate) fn assert_keyspace(app: &ConsensusApplication) -> BTreeSet<String> {
    let families = families();
    let mut seen = BTreeSet::new();
    let mut problems = Vec::new();
    for item in app.storage.db.iterator(IteratorMode::Start) {
        let (key, _) = item.unwrap();
        let shown = String::from_utf8_lossy(&key).into_owned();
        match family_of(&families, &key) {
            None => problems.push(format!("not in the inventory: {shown}")),
            Some(f) => {
                if f.committed != selected(&key, true) {
                    problems.push(format!(
                        "{shown}: inventory says {} but the tree says otherwise",
                        f.pattern
                    ));
                }
                seen.insert(f.pattern.clone());
            }
        }
    }
    problems.dedup();
    assert!(
        problems.is_empty(),
        "key space (STATE-001):\n{}",
        problems.join("\n")
    );
    seen
}

#[test]
fn inventory_patterns_are_unique_and_classified_as_the_tree_selects_them() {
    let families = families();
    let mut patterns = BTreeSet::new();
    for f in &families {
        assert!(
            patterns.insert(f.pattern.clone()),
            "duplicate {}",
            f.pattern
        );
        // A prefix family's literal is a key of that family for selection.
        assert_eq!(f.committed, selected(&f.literal, true), "{}", f.pattern);
    }
}

#[test]
fn every_committed_prefix_and_key_has_an_inventory_family() {
    let families = families();
    let mut required: Vec<&[u8]> = STATE_PREFIXES.to_vec();
    required.push(crate::runtime::governance_store::PREFIX.as_bytes());
    for prefix in required {
        assert!(
            families
                .iter()
                .any(|f| f.committed && f.literal.starts_with(prefix)),
            "no family under {}",
            String::from_utf8_lossy(prefix)
        );
    }
    for key in state_keys(true) {
        let f = family_of(&families, key).unwrap();
        assert!(f.exact && f.committed, "{}", String::from_utf8_lossy(key));
    }
}
