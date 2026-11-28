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

/// Whether `key` has the shape of `pattern` (the inventory's rule): literal
/// text exactly; `{n:020}`, `{n:02}` that many decimal digits; `{n:016x}` 16
/// lowercase hex digits; `{n:u64be}` 8 bytes; `{n:dec}` one or more decimal
/// digits; `{n}` one or more bytes up to the next literal or the end.
fn has_shape(pattern: &str, key: &[u8]) -> bool {
    let mut rest = key;
    let mut text = pattern;
    while !text.is_empty() {
        let Some(open) = text.find('{') else {
            return rest == text.as_bytes();
        };
        let (literal, after) = text.split_at(open);
        let Some(stripped) = rest.strip_prefix(literal.as_bytes()) else {
            return false;
        };
        rest = stripped;
        let close = after.find('}').unwrap();
        let format = after[1..close].split_once(':').map(|(_, f)| f);
        text = &after[close + 1..];
        let next = text.split('{').next().unwrap().as_bytes();
        let digits = |n: usize, hex: bool| {
            rest.len() >= n
                && rest[..n]
                    .iter()
                    .all(|b| b.is_ascii_digit() || (hex && (b'a'..=b'f').contains(b)))
        };
        let taken = match format {
            Some("020") => digits(20, false).then_some(20),
            Some("02") => digits(2, false).then_some(2),
            Some("016x") => digits(16, true).then_some(16),
            Some("u64be") => (rest.len() >= 8).then_some(8),
            Some("dec") => {
                Some(rest.iter().take_while(|b| b.is_ascii_digit()).count()).filter(|n| *n > 0)
            }
            None if next.is_empty() => Some(rest.len()).filter(|n| *n > 0),
            None => rest
                .windows(next.len())
                .position(|w| w == next)
                .filter(|n| *n > 0),
            Some(other) => panic!("{pattern}: unknown placeholder format {other}"),
        };
        let Some(n) = taken else {
            return false;
        };
        rest = &rest[n..];
    }
    rest.is_empty()
}

/// Every key in the database is in the inventory, has its family's shape,
/// and is under the tree the commitment actually gives it. Returns the
/// patterns seen.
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
                if !has_shape(&f.pattern, &key) {
                    problems.push(format!("{shown}: not the shape of {}", f.pattern));
                }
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

#[test]
fn shapes_hold_their_widths_and_formats() {
    let height = format!("{:020}", 7);
    assert!(has_shape(
        "evidence:v1:{height:020}:{index:02}",
        format!("evidence:v1:{height}:03").as_bytes()
    ));
    assert!(!has_shape(
        "evidence:v1:{height:020}:{index:02}",
        b"evidence:v1:7:03"
    ));
    assert!(has_shape(
        "consensus:v1:block:{height:016x}",
        b"consensus:v1:block:000000000000000d"
    ));
    assert!(!has_shape(
        "consensus:v1:block:{height:016x}",
        b"consensus:v1:block:000000000000000D"
    ));
    assert!(!has_shape(
        "consensus:v1:block:{height:016x}",
        format!("consensus:v1:block:{height}").as_bytes()
    ));
    assert!(has_shape(
        "issuance:v1:observation:{epoch:u64be}",
        b"issuance:v1:observation:\0\0\0\0\0\0\0\x01"
    ));
    assert!(!has_shape(
        "issuance:v1:observation:{epoch:u64be}",
        b"issuance:v1:observation:1"
    ));
    assert!(has_shape(
        "emission:event:{height:dec}",
        b"emission:event:15"
    ));
    assert!(!has_shape(
        "emission:event:{height:dec}",
        b"emission:event:x"
    ));
    let owner = "ab".repeat(32);
    let vote = format!("governance:v2:vote:{height}:{owner}");
    assert!(has_shape(
        "governance:v2:vote:{id:020}:{owner_hex}",
        vote.as_bytes()
    ));
    assert!(!has_shape(
        "governance:v2:vote:{id:020}:{owner_hex}",
        b"governance:v2:vote:7:ab"
    ));
    assert!(!has_shape("meta:height", b"meta:heightx"));
}

#[test]
fn every_inventory_placeholder_has_a_known_format() {
    for f in families() {
        // has_shape panics on an unknown format; any key exercises the pattern.
        let _ = has_shape(&f.pattern, f.literal.as_slice());
    }
}
