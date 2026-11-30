"""The genesis input resolver and the synthetic rehearsal records (E05-d). No production input is selected."""
import copy
import json
from pathlib import Path
import unittest
import genesis_rehearsal_records as records_module
import resolve_genesis_inputs as r

HERE = Path(__file__).resolve().parent
LAUNCH = HERE.parents[2]/'launch'
REHEARSAL = HERE/'fixtures'/'genesis-rehearsal'
# The production-profile rehearsal on the staging chain (A7).
PRODUCTION = HERE/'fixtures'/'genesis-production-rehearsal'
NOT_GENESIS = ('config.toml', 'service.', 'monitor.', 'emergency verifier', 'config/pqc', '(')


class ResolverTests(unittest.TestCase):
    def setUp(self):
        self.values = json.loads((LAUNCH/'E05_VALUES.json').read_text())
        self.proposals = json.loads((LAUNCH/'genesis'/'PROPOSALS.json').read_text())
        self.records = json.loads((REHEARSAL/'records.json').read_text())

    def resolve(self): return r.resolve(self.values, self.proposals, self.records)

    def refused(self, message):
        with self.assertRaises(ValueError) as caught: self.resolve()
        self.assertIn(message, str(caught.exception))

    def entry(self, name): return next(v for v in self.values['values'] if v['name'] == name)

    def reopen(self, name):
        # Every genesis value is approved; reopen one, with a labeled proposal, to test the proposal rules.
        entry = self.entry(name)
        entry['status'] = 'OPEN'
        self.proposals['values'][name] = {'value': entry.pop('approved'), 'status': 'MEASURE_PLACEHOLDER', 'basis': 'test'}
        del entry['approval_record']

    def test_the_committed_rehearsal_is_current(self):
        inputs, report = self.resolve()
        self.assertEqual(r.render(inputs), (REHEARSAL/'inputs.json').read_text(), 'rerun resolve_genesis_inputs.py')
        self.assertEqual(r.render(report), (REHEARSAL/'resolution.json').read_text(), 'rerun resolve_genesis_inputs.py')

    def test_the_synthetic_records_are_reproducible(self):
        text = json.dumps(records_module.records(), indent=2, sort_keys=True) + '\n'
        self.assertEqual(text, (REHEARSAL/'records.json').read_text(), 'rerun genesis_rehearsal_records.py')
        text = json.dumps(records_module.records(staging=True), indent=2, sort_keys=True) + '\n'
        self.assertEqual(text, (PRODUCTION/'records.json').read_text(), 'rerun genesis_rehearsal_records.py --staging')

    def test_the_committed_production_rehearsal_is_current(self):
        records = json.loads((PRODUCTION/'records.json').read_text())
        inputs, report = r.resolve(self.values, self.proposals, records, mode='production')
        self.assertEqual(r.render(inputs), (PRODUCTION/'inputs.json').read_text(), 'rerun resolve_genesis_inputs.py --mode production')
        self.assertEqual(r.render(report), (PRODUCTION/'resolution.json').read_text())
        self.assertEqual((inputs['mode'], inputs['chain_id'], inputs['network']), ('production', 'dytallix-staging-1', 'testnet'))
        # Labeled proposals and synthetic records keep it ineligible.
        self.assertFalse(report['production_eligible'])

    def accept(self):
        """Accepted records naming the approved identity (D13-Q01), with every proposal approved."""
        self.records.update(status='ACCEPTED', chain_id='dytallix-mainnet-1', network='mainnet', genesis_time='2027-01-07T14:00:00Z')
        for name, proposal in self.proposals['values'].items():
            self.entry(name).update(status='APPROVED', approved=proposal['value'], approval_record='approvals/test.json')
        self.proposals['values'] = {}

    def test_eligibility_needs_the_production_mode_approved_values_and_accepted_records(self):
        self.records.update(chain_id='dytallix-mainnet-1', genesis_time='2027-01-07T14:00:00Z')
        self.records['status'] = 'ACCEPTED'
        for name, proposal in self.proposals['values'].items():
            entry = self.entry(name)
            entry.update(status='APPROVED', approved=proposal['value'], approval_record='approvals/test.json')
        self.proposals['values'] = {}
        self.assertTrue(r.resolve(self.values, self.proposals, self.records, mode='production')[1]['production_eligible'])
        self.assertFalse(r.resolve(self.values, self.proposals, self.records, mode='rehearsal')[1]['production_eligible'])
        with self.assertRaises(ValueError):
            r.resolve(self.values, self.proposals, self.records, mode='staging')

    def test_eligibility_needs_the_approved_network_identity(self):
        self.accept()
        _, report = r.resolve(self.values, self.proposals, self.records, mode='production')
        self.assertTrue(report['production_eligible'])
        self.assertEqual(report['identity'], {'approved': 'genesis/IDENTITY.json', 'differences': []})
        for field, value, reason in (('chain_id', 'dytallix-1', 'chain_id'), ('network', 'testnet', 'network'),
                                     ('genesis_time', '2027-01-07T15:00:00Z', '14:00:00'), ('genesis_time', '2027-01-09T14:00:00Z', 'Friday')):
            self.setUp(); self.accept(); self.records[field] = value
            _, report = r.resolve(self.values, self.proposals, self.records, mode='production')
            self.assertFalse(report['production_eligible'], field)
            self.assertTrue(any(reason in d for d in report['identity']['differences']), report['identity'])

    def test_the_handover_authority_is_the_upgrade_custodians(self):
        inputs, _ = self.resolve()
        self.assertEqual(set(inputs['root']['handover']), {'max_signatures', 'min_notice_blocks', 'max_validity_blocks', 'max_anchor_age_blocks'})
        self.assertEqual(inputs['root']['upgrade']['min_notice_blocks'], 120960)
        self.assertEqual(inputs['root']['handover']['min_notice_blocks'], 120960)
        # A separate handover record is refused.
        self.records['root']['handover'] = {'authority_epoch': 1, 'keys': []}
        self.refused('records.root')

    def test_a_rehearsal_is_never_production_eligible(self):
        _, report = self.resolve()
        self.assertFalse(report['production_eligible'])
        self.assertEqual(self.records['status'], 'SYNTHETIC')
        self.assertTrue(all(p['status'] in r.PROPOSAL_STATUSES for p in self.proposals['values'].values()))

    def test_approved_values_are_used_as_approved(self):
        inputs, report = self.resolve()
        self.assertEqual(inputs['ordinary']['gas_price'], 10)
        self.assertEqual(inputs['lifecycle']['min_self_bond'], '100000000000')
        self.assertEqual(inputs['issuance']['controller']['soft']['proportional'], 17280000000000)
        source = {v['name']: v['source'] for v in report['values']}
        self.assertEqual(source['ordinary_minimum_gas'], 'APPROVED')
        self.assertEqual(source['queue_max_entries'], 'APPROVED')
        self.assertEqual(inputs['ordinary']['queue_max_entries'], 2000)

    def test_every_genesis_value_is_resolved_or_derived(self):
        for v in self.values['values']:
            if v['path'].startswith(NOT_GENESIS): continue
            if v['tier'] == 'derived' and v['name'] not in r.VALUES: continue
            self.assertIn(v['name'], r.VALUES, f'{v["name"]} ({v["path"]}) has no place in the build inputs')

    def test_a_proposal_for_an_approved_value_is_refused(self):
        self.proposals['values']['min_self_bond'] = {'value': '1', 'status': 'PROPOSED', 'basis': 'stale'}
        self.refused('proposals for approved values')

    def test_an_open_value_needs_a_proposal(self):
        self.reopen('queue_max_entries')
        del self.proposals['values']['queue_max_entries']
        self.refused('queue_max_entries: open with no proposal')

    def test_unknown_and_unused_names_are_refused(self):
        self.proposals['values']['no_such_value'] = {'value': 1, 'status': 'PROPOSED', 'basis': 'x'}
        self.refused('unknown values')
        del self.proposals['values']['no_such_value']
        # A host value, reopened: a proposal for an approved one is refused before this check.
        self.entry('mempool_size')['status'] = 'OPEN'
        self.proposals['values']['mempool_size'] = {'value': 1, 'status': 'PROPOSED', 'basis': 'x'}
        self.refused('does not use')

    def test_a_proposal_carries_a_label(self):
        self.reopen('queue_max_entries')
        self.proposals['values']['queue_max_entries']['status'] = 'APPROVED'
        self.refused('proposal status')

    def test_values_keep_their_types(self):
        self.reopen('queue_max_entries')
        self.proposals['values']['queue_max_entries']['value'] = 'ten thousand'
        self.refused('queue_max_entries')
        self.proposals['values']['queue_max_entries']['value'] = 10000
        self.entry('ordinary_action_costs')['approved'] = [5000] * 11
        self.refused('ordinary_action_costs')

    def test_a_repeated_action_class_is_refused(self):
        # A second row for class 1 must not silently replace the first's digest.
        first = self.records['governance_action_classes'][0]
        self.records['governance_action_classes'].append(dict(first, approval_digest='ab' * 32))
        self.refused('action class')

    def test_records_are_synthetic_or_accepted(self):
        self.records['status'] = 'DRAFT'
        self.refused('records status')

    def test_the_upgrade_authority_uses_the_approved_parameter_set(self):
        self.records['root']['upgrade']['parameter_set'] = 'SLH-DSA-SHA2-256s'
        self.refused('SLH-DSA-SHAKE-256s')

    def test_records_may_approve_operators_genesis_does_not_register(self):
        # A staging chain's attack campaign (P01, 5 November 2026): passed to
        # the builder, which refuses any on mainnet, and never eligible.
        self.records['approved_operators'] = [{'validator_id': 'validator-9', 'operator': 'operator-1'}]
        inputs, report = self.resolve()
        self.assertEqual(inputs['approved_operators'], [{'validator_id': 'validator-9', 'operator': 'operator-1'}])
        self.assertIn('record:approved_operators', [v['name'] for v in report['values']])
        self.records['approved_operators'] = [{'validator_id': 'validator-9'}]
        self.refused('exact fields')
        self.records['approved_operators'] = []
        self.refused('non-empty list')

    def test_records_have_exact_fields(self):
        extra = copy.deepcopy(self.records)
        extra['operator_contacts'] = []
        self.records = extra
        self.refused('exact fields')


if __name__ == '__main__': unittest.main(verbosity=2)
