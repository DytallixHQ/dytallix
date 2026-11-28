# State key space v1 (STATE-001)

Status: proposed. The inventory and its test are built; the layout freeze
awaits P01 ([proposal](../../../launch/proposals/STATE_001_LAYOUT_FREEZE_2026-11-28.md)).
Covers the STATE-001 row of the [E04 triage](../mainnet/e04-requirement-triage.md):
the commitment is frozen (the JMT state tree of
[state root v2](state-root-v2.md)), and this document names the layout it
commits.

## The rule

Every key in a node's RocksDB database belongs to exactly one family of
[state-keyspace-v1.json](state-keyspace-v1.json), the machine-readable
inventory. A key's family is the one with the longest literal (the pattern up
to its first `{`); a pattern without `{` is a single key. The key must also
have the family's shape: `{n:020}` and `{n:02}` that many decimal digits,
`{n:016x}` 16 lowercase hex digits, `{n:u64be}` 8 bytes, `{n:dec}` one or
more decimal digits, `{n}` one or more bytes up to the next literal. Each
family is:

- **committed**: in the state tree, so its bytes are part of the application
  hash every node agrees on. These are exactly the keys
  `consensus_settlement::selected` takes: the prefixes in `STATE_PREFIXES`, the
  individual keys in `state_keys`, and `governance:v2:` under a governance
  candidate.
- **local**: kept by this node only (block records in its retained window, the
  head, the state tree's own nodes, the startup checkpoint). Two honest nodes
  may differ here; snapshots carry what a restore needs.

## Encoding conventions

- Keys start with an ASCII module prefix and a version segment (`v1:`,
  `v2:`), then the record's own part. An address is its bech32 text; an ID,
  an owner or a digest is lowercase hex. Two families are binary after their
  prefix: the 8-byte big-endian epochs in `issuance:` and `adaptive:` keys
  (`{epoch:u64be}`), and the state tree's own node keys (`merkle:`).
- Heights and sequence numbers in keys are zero-padded so that byte order is
  numeric order: 20 decimal digits (`{height:020}`), or 16 hex digits for block
  records (`{height:016x}`). `emission:event:{height:dec}` is unpadded decimal;
  it is read by exact key only and at most two are held, so its order never
  matters today.
- Values are each module's own encoding (JSON or fixed-int bincode). The
  inventory does not describe or check them.

## Families

"Seen" is whether the chain tests that call `assert_keyspace` produce the
family today. A family not seen is still checked by name and tree when it
appears.

| Pattern | Tree | Contents | Seen |
| --- | --- | --- | --- |
| `acct:account:{address}` | committed | account model v2: the account record (address format, keys, policy) | no |
| `acct:balances:{address}` | committed | liquid uDGT and uDRT of an account | yes |
| `acct:nonce:{address}` | committed | the account's next nonce | yes |
| `evidence:v1:{height:020}:{index:02}` | committed | a committed misbehaviour evidence fact (bincode) | no |
| `dms:config:{owner}` | committed | a dead-man switch configuration (bincode), written by the settlement path; a node with the combined ordinary profile refuses a database that holds one | no |
| `emission:event:{height:dec}` | committed | the block's emission event; block H removes H-2 | yes |
| `emission:pool:{name}` | committed | an emission pool balance | yes |
| `emission:last_height` | committed | height of the last emission | yes |
| `emission:circulating_supply` | committed | circulating uDRT | yes |
| `staking:delegator:{address}` | committed | a delegator's bonds, pending bonds and unbonding entries | yes |
| `staking:total_stake` | committed | total bonded uDGT | yes |
| `staking:reward_index` | committed | cumulative reward index | no |
| `staking:reward_rate_bps` | committed | reward rate in basis points | no |
| `staking:reward_residual` | committed | undistributed reward remainder | no |
| `staking:pending_emission` | committed | emission awaiting distribution | no |
| `rewards:v2:state` | committed | reward runtime state | yes |
| `issuance:v1:state` | committed | issuance timing state and journal window | yes |
| `issuance:v1:observation:{epoch:u64be}` | committed | an epoch's issuance observation | yes |
| `adaptive:v1:base` | committed | adaptive emission base | no |
| `adaptive:v1:head` | committed | adaptive emission head | yes |
| `adaptive:v1:event:{epoch:u64be}` | committed | an adaptive emission event | yes |
| `lifecycle:v1:state` | committed | validator lifecycle: set, keys, history window | yes |
| `penalty:v1:state` | committed | penalty custody state | yes |
| `recovery:v2:header` | committed | recovery book header | yes |
| `recovery:v2:account:{id}` | committed | an account's recovery policy and sequence | yes |
| `recovery:v2:origin:{id}` | committed | a recovery origin record | yes |
| `recovery:v2:receipt:{id}` | committed | a sponsored operation's receipt, pruned at its expiry | no |
| `recovery:v2:operation:{operation}` | committed | a consumed operation | no |
| `recovery:v2:expiry:{height:020}:{id}` | committed | expiry index for receipt pruning | no |
| `supply:account_totals` | committed | running liquid uDGT and uDRT totals | yes |
| `supply:dgt_minted` | committed | uDGT issued at genesis | yes |
| `supply:drt_burned` | committed | uDRT burned | yes |
| `supply:drt_genesis` | committed | uDRT at genesis | yes |
| `genesis:monetary:v1` | committed | the monetary genesis | yes |
| `root:authorization:v1` | committed | the root genesis authorization | no |
| `ordinary:v1:state` | committed | ordinary transaction state (fee profile, reservations, receipts in their window) in one value; no other key under ordinary: is allowed | yes |
| `consensus:emergency:v1:state` | committed | emergency freeze state | no |
| `consensus:emergency:v1:receipt:{sequence:020}` | committed | an emergency control receipt | no |
| `consensus:emergency:v1:receipt-index` | committed | receipt index state | no |
| `consensus:emergency:v1:receipt-by-sha256:{digest}` | committed | receipt by digest | no |
| `consensus:upgrade:v1:state` | committed | upgrade v1 state | no |
| `consensus:upgrade:v1:receipt:{sequence:020}` | committed | upgrade v1 receipt | no |
| `consensus:upgrade:v2:state` | committed | upgrade v2 state | no |
| `consensus:upgrade:v2:receipt:{sequence:020}` | committed | upgrade v2 receipt | no |
| `consensus:release-handover:v1:state` | committed | release handover state | no |
| `consensus:release-handover:v1:receipt:{sequence:020}` | committed | release handover receipt | no |
| `consensus:release-handover:v1:restart:{sequence:020}` | committed | signed restart authorization record | no |
| `consensus:root-authority:v1` | committed | root authority (kit epoch and keys) | no |
| `consensus:root-authority:receipt:{sequence:020}` | committed | kit replacement receipt | no |
| `governance:v2:header` | committed | governance header (next proposal ID); only with a governance candidate | yes |
| `governance:v2:parameters` | committed | governed parameters | yes |
| `governance:v2:proposal:{id:020}` | committed | a proposal | yes |
| `governance:v2:vote:{id:020}:{owner_hex}` | committed | a vote | no |
| `governance:v2:weight:{height:020}:{owner_hex}` | committed | a voter's snapshot weight | no |
| `governance:v2:snapshot:{height:020}` | committed | a weight snapshot header | no |
| `governance:v2:due:{height:020}:{id:020}` | committed | a proposal due at a height | yes |
| `consensus:v1:config` | committed | the consensus configuration (mode) | yes |
| `meta:chain_id` | committed | the chain ID | yes |
| `execution:v1:withheld_udrt` | committed | fees withheld for the block | yes |
| `consensus:v1:head` | local | the committed head (height, application hash, state root) | yes |
| `consensus:v1:block:{height:016x}` | local | a block record in the retained window | yes |
| `consensus:v1:retained` | local | oldest retained block record height | yes |
| `consensus:v1:genesis_source` | local | the genesis source bytes | yes |
| `consensus:v1:genesis_app_hash` | local | the genesis application hash | yes |
| `local:v1:startup-checkpoint` | local | the startup checkpoint | yes |
| `merkle:node:{node_key}` | local | a state tree node (the tree itself, not in it) | yes |
| `merkle:value:{key_hash}` | local | a state tree leaf value by key hash | no |
| `meta:height` | local | committed height | yes |
| `meta:best_hash` | local | committed block hash | yes |

Keys the complete check refuses and the inventory leaves out: the legacy
`tx:`, `rcpt:`, `execution:block:`, `execution:v1:receipt:` and `blk_`
records, `gov:` and any `governance:` key outside `governance:v2:`, and any
key under `ordinary:` but `ordinary:v1:state`.

## Checks

`src/keyspace_tests.rs` (in `cargo test --workspace`, so in the Mainnet CI):

- every inventory family is unique and classified as `selected` classifies
  its literal;
- every committed prefix and individual state key has a family;
- every placeholder's format is known, and the shapes hold their widths;
- `assert_keyspace` walks a whole database and fails on any key with no
  family, without its family's shape, or under the wrong tree. Chains that
  call it: the snapshot restore (source and restored node), the nine recovery
  actions, a penalty chain and its restore, consecutive key rotations,
  governance proposals and the validator registry, and four ordinary chains
  (receipts, a paid failure, a receipt pruned, a protected dead-man switch).

What the check catches: a key under a new prefix, a key under the wrong tree,
and a key whose width or format differs from its family's, in every family the
chains above produce. What it does not: a change to a family no chain test
produces ("Seen: no", including the release handover family, whose chain test
needs a signing helper and is ignored in CI), and any change to a value's
encoding. Those are caught only in review of this file and of the code.
