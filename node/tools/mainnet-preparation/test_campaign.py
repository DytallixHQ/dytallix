"""The campaign driver: counts every type and fault against its approved
count from verified records, plans the next batch, and stops on any
success."""
import json
import unittest

import attacks
import campaign
import results
import test_results
from test_results import ENGINE, NATIVE, attack_record, host_loss, rebuild, record, row


def scenario(name, **over):
    return test_results.Network.scenario(None, name, **over)


class Campaign(unittest.TestCase):
    def lines(self, **files):
        return campaign.count(NATIVE, ENGINE, **files)

    def find(self, lines, part, kind):
        return next(r for r in lines if (r['part'], r['type']) == (part, kind))

    def test_nothing_run_lists_every_type_short_of_its_approved_count(self):
        lines = self.lines()
        for family, tool in results.ATTACK_FAMILIES.items():
            for kind in tool.REASONS:
                r = self.find(lines, family, kind)
                self.assertEqual((r['done'], r['remaining']), (0, r['target']))
        self.assertEqual(self.find(lines, 'transactions', 'invalid_signature')['target'], 3000)
        self.assertEqual(self.find(lines, 'endpoint_rpc', next(iter(results.endpoints.REASONS)))['target'], 30)
        self.assertEqual(self.find(lines, 'network', 'wrong_key_peer')['runner'], 'E03 negative-peer runner')
        self.assertEqual(self.find(lines, 'faults', 'process_kill')['target'], 30)
        self.assertEqual(self.find(lines, 'heavy', 'restore')['target'], 3)

    def test_records_count_toward_each_type_and_fault(self):
        attack = attack_record(10)
        faults_file = record([scenario('partition'), scenario('latency'), row('process_kill', 20)])
        lines = self.lines(attack_files=[attack, attack], fault_files=[faults_file],
                           restore_files=[rebuild(3600)], recovery_files=[host_loss(3600)])
        for kind, reason in attacks.REASONS.items():
            self.assertEqual(self.find(lines, 'transactions', kind)['done'], 20)
        self.assertEqual(self.find(lines, 'network', 'partition')['done'], 1)
        self.assertEqual(self.find(lines, 'network', 'loss')['done'], 0)
        self.assertEqual(self.find(lines, 'faults', 'process_kill')['done'], 1)
        self.assertEqual((self.find(lines, 'heavy', 'restore')['done'], self.find(lines, 'heavy', 'recovery')['done']),
                         (1, 1))

    def test_the_plan_batches_each_runner_and_names_parts_with_no_runner(self):
        lines = self.lines(attack_files=[attack_record(2990)])
        result = campaign.plan(lines, batch=500)
        self.assertEqual(result['status'], 'in_progress')
        transactions = [s for s in result['steps'] if s['part'] == 'transactions']
        self.assertEqual([(s['attempts'], sorted(s['types'])) for s in transactions], [(10, sorted(attacks.REASONS))])
        governance = next(s for s in result['steps'] if s['part'] == 'governance')
        self.assertEqual((governance['runner'], governance['attempts']), ('governance.py run', 500))
        # The network faults are scheduled once, under the network family.
        self.assertFalse([s for s in result['steps'] if s['part'] == 'faults' and 'partition' in s['types']])
        self.assertTrue([s for s in result['steps'] if s['part'] == 'faults' and s['types'] == ['process_kill']])
        self.assertEqual({b['part'] for b in result['no_runner']}, {'staking', 'root_controls'})

    def test_any_success_or_other_refusal_stops_the_campaign(self):
        lines = self.lines(attack_files=[attack_record(5, admitted=('invalid_signature',))])
        stopped = campaign.plan(lines, batch=500)
        self.assertEqual(stopped['status'], 'stopped')
        self.assertEqual(stopped['steps'], [])
        self.assertIn('transactions.invalid_signature: 1 succeeded', stopped['stops'])
        lines = self.lines(fault_files=[record([scenario('partition', recovered_height=90)])])
        self.assertEqual(campaign.plan(lines, batch=500)['status'], 'stopped')
        lines = self.lines(attack_files=[attack_record(5, other=('stale_nonce',))])
        self.assertIn('refused for another reason', campaign.plan(lines, batch=500)['stops'][0])

    def test_an_edited_record_is_refused(self):
        raw, rows = attack_record(3)
        edited = json.loads(raw)
        edited['types']['invalid_signature']['counts']['refused'] = 3000
        with self.assertRaises(results.Failed):
            self.lines(attack_files=[(json.dumps(edited).encode(), rows)])
        with self.assertRaises(campaign.Failed):
            self.lines(fault_files=[record([scenario('partition')]).replace(b'"partition"', b'"latency"', 1)])

    def test_a_batch_must_be_positive(self):
        with self.assertRaises(campaign.Failed):
            campaign.plan(self.lines(), batch=0)


class RealHostRunners(unittest.TestCase):
    """The run commands the plan names for the governance and recovery
    families hand their arguments to the campaign the CI step runs."""

    def run_main(self, module, extra):
        import sys
        from pathlib import Path
        from unittest import mock
        argv = [f'{module.__name__}.py', 'run', '--cli', '/c', '--home', '/h', '--fleet', '/f', '--out', '/o',
                '--application-config', '/a', '--genesis', __file__, '--engine-genesis', __file__,
                '--funder', 'ecosystem-growth', '--validator', '10.0.0.1:26658', '--attempts', '7',
                '--types', ','.join(list(module.REASONS)[:1])] + extra
        with mock.patch.object(sys, 'argv', argv), \
                mock.patch.object(module, 'run_campaign', return_value={'status': module.PASS}) as run, \
                mock.patch.object(module, 'report'):
            self.assertEqual(module.main(), 0)
        args = run.call_args.args
        self.assertEqual(args[:7], (Path('/c'), Path('/h'), Path('/f'), Path('/o'), Path('/a'), 'ecosystem-growth',
                                    '10.0.0.1:26658'))
        return args

    def test_governance_run(self):
        import governance
        args = self.run_main(governance, [])
        self.assertEqual(args[7:9], (7, [next(iter(governance.REASONS))]))

    def test_recovery_run_takes_the_channel_pin(self):
        import account_recovery
        from pathlib import Path
        args = self.run_main(account_recovery, ['--pin', '/pin.json'])
        self.assertEqual(args[7:10], (Path('/pin.json'), 7, [next(iter(account_recovery.REASONS))]))

    def test_an_unknown_type_or_no_attempts_is_refused(self):
        import sys
        import governance
        from unittest import mock
        base = ['governance.py', 'run', '--cli', '/c', '--home', '/h', '--fleet', '/f', '--out', '/o',
                '--application-config', '/a', '--genesis', __file__, '--engine-genesis', __file__,
                '--funder', 'x', '--validator', 'y']
        for extra in (['--types', 'nope'], ['--attempts', '0']):
            with mock.patch.object(sys, 'argv', base + extra), mock.patch.object(governance, 'run_campaign') as run, \
                    mock.patch('sys.stderr'):
                self.assertEqual(governance.main(), 1)
                run.assert_not_called()


if __name__ == '__main__':
    unittest.main()
