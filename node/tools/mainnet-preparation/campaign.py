#!/usr/bin/env python3
"""The statistical campaign driver (simulation plan, statistical campaign):
it counts the attempts and repetitions the evidence holds to date, per attack
type and per fault, against the approved counts, and plans the next batch
for the tools that run each part.

  campaign.py status --genesis NATIVE_GENESIS --engine-genesis ENGINE_GENESIS \
      [--faults FILE ...] [--restores FILE ...] [--recoveries FILE ...] [--attacks FILE ...] [--json]
  campaign.py plan ... (as status) [--batch N]

Every record is re-verified exactly as the results collector (results.py)
verifies it before publishing, and the counting is the collector's own: an
attack type's attempts are its refusals for its own reason; a network fault
is an attempt when it took hold and its sentry caught back up; a quick or
heavy fault is a repetition when its record is conclusive. The approved
counts come from the launch page's definitions (campaign.<family>.attempts)
and the collector's repetitions (30 per quick fault, 3 per heavy fault;
P01, 10 November 2026).

The campaign stops when anything succeeds: an admitted attack, a fault that
lost history or never recovered, or a FAIL. `plan` then plans nothing and
names what to fix ("Any successful attack is a defect, fixed before the
freeze"). Otherwise it lists, per runner, the types still short of their
count and the attempts for the next batch (at most --batch per type).
A part with no runner on the staging hosts is listed as such, never run.

It plans; it runs nothing and touches no host. Each batch is run by its own
tool under its own approval.
"""
import argparse
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import faults  # noqa: E402
import launch_dashboard  # noqa: E402
import results  # noqa: E402

ROOT = results.ROOT
# Quick faults: the fault injector's scenarios on the sentry and the
# validator's process restart; host loss is its own runner. The plan's
# "sentry restart" is counted as process_kill (a kill, then the restart),
# an assumption for P01 to confirm: no approval names it separately.
QUICK_FAULTS = tuple(spec['name'] for spec in faults.SCENARIOS) + ('validator_restart', 'host_loss')
HEAVY_FAULTS = tuple(results.HEAVY_KPIS)
# What runs each part on the staging hosts. None: no real-host runner yet.
RUNNERS = {
    'transactions': 'attacks.py run',
    'endpoint_rpc': 'endpoints.py run',
    'floods': 'flood_workers.py (load machines, R03)',
    'governance': 'governance.py run',
    'recovery': 'account_recovery.py run',
    'staking': None,
    'root_controls': None,
    'network': 'faults.py run --scenarios',
    'network_e03': 'E03 negative-peer runner',
    'quick': 'faults.py run --scenarios',
    'validator_restart': 'faults.py run --host validator-1 --scenarios validator_restart',
    'host_loss': 'faults.py host-loss --execute',
    'restore': 'restore_drill.py',
    'recovery_drill': 'recovery.py (T9)',
}
# Why a family has no real-host runner (a founder decision, not code alone).
NO_RUNNER = {
    'staking': 'a registration with a registered key reads the validator key in place on its host (key operation)',
    'root_controls': 'genuine controls need the root kits, held by their five holders',
}


class Failed(Exception):
    pass


def require(ok, message):
    if not ok:
        raise Failed(message)


def targets(root=ROOT):
    defined = {k['id']: k for k in json.loads((Path(root) / launch_dashboard.DEFINITIONS).read_bytes())['kpis']}
    return {family: defined[f'campaign.{family}.attempts']['target']
            for family in list(results.ATTACK_FAMILIES) + ['network']}


def line(part, kind, done, target, runner, successes=0):
    return {'part': part, 'type': kind, 'done': done, 'target': target, 'remaining': max(target - done, 0),
            'successes': successes, 'runner': runner}


def count(genesis_bytes, engine_genesis_bytes, fault_files=(), restore_files=(), recovery_files=(),
          attack_files=(), root=ROOT):
    """One line per attack type and per fault, from every record to date."""
    wanted = targets(root)
    lines = []
    families, _, _ = results.attack_records(attack_files, genesis_bytes, engine_genesis_bytes)
    for family, tool in results.ATTACK_FAMILIES.items():
        refused = {kind: 0 for kind in tool.REASONS}
        admitted = {kind: 0 for kind in tool.REASONS}
        other = {kind: 0 for kind in tool.REASONS}
        for record in families.get(family, []):
            for kind, found in record['types'].items():
                require(kind in tool.REASONS, f'{kind} is not a {family} attack type')
                refused[kind] += found['counts']['refused']
                admitted[kind] += found['counts']['admitted']
                other[kind] += found['counts']['refused_other']
        for kind in tool.REASONS:
            row = line(family, kind, refused[kind], wanted[family], RUNNERS[family], admitted[kind])
            row['refused_other'] = other[kind]
            lines.append(row)
    rows = []
    for raw in fault_files:
        record = json.loads(raw)
        try:
            faults.verify(record, genesis_bytes, engine_genesis_bytes)
        except (faults.Failed, KeyError, TypeError) as error:
            raise Failed(f'a fault record does not verify: {error}')
        rows += record['scenarios']
    network = {kind: [0, 0] for kind in results.NETWORK_TYPES}
    quick = {kind: [0, 0] for kind in QUICK_FAULTS}
    for row in rows:
        outcome = results.network_outcome(row) if row['name'] in results.NETWORK_FAULTS else None
        if outcome is not None:
            network[row['name']][0 if outcome == 'refused' else 1] += 1
        if row['name'] in quick and row.get('status') in (faults.PASS, faults.FAIL):
            quick[row['name']][0] += 1
            quick[row['name']][1] += row['status'] == faults.FAIL
    for kind, (done, lost) in network.items():
        runner = RUNNERS['network'] if kind in results.NETWORK_FAULTS else RUNNERS['network_e03']
        lines.append(line('network', kind, done, wanted['network'], runner, lost))
    for kind, (done, failed) in quick.items():
        runner = RUNNERS.get(kind, RUNNERS['quick'])
        lines.append(line('faults', kind, done, results.QUICK_REPETITIONS, runner, failed))
    for kind, files in (('restore', restore_files), ('recovery', recovery_files)):
        samples, _ = results.heavy_samples(kind, files, genesis_bytes)
        failed = sum(status == faults.FAIL for status, _, _ in samples)
        runner = RUNNERS['restore' if kind == 'restore' else 'recovery_drill']
        lines.append(line('heavy', kind, len(samples), results.HEAVY_REPETITIONS, runner, failed))
    return lines


def plan(lines, batch):
    """The next batch, or what stops the campaign."""
    require(batch > 0, 'the batch must be positive')
    stops = [f'{r["part"]}.{r["type"]}: {r["successes"]} succeeded' for r in lines if r['successes']]
    stops += [f'{r["part"]}.{r["type"]}: {r["refused_other"]} refused for another reason; fix its reason'
              for r in lines if r.get('refused_other')]
    if stops:
        return {'status': 'stopped', 'stops': stops, 'steps': []}
    steps, blocked = {}, []
    for r in lines:
        # A network fault's runs are also its quick fault repetitions; the
        # network count is the stricter one, so it alone schedules them.
        if not r['remaining'] or (r['part'] == 'faults' and r['type'] in results.NETWORK_FAULTS):
            continue
        if r['runner'] is None:
            blocked.append({'part': r['part'], 'type': r['type'], 'remaining': r['remaining'],
                            'why': NO_RUNNER[r['part']]})
            continue
        # One step per runner and count, so no type runs past its batch.
        steps.setdefault((r['part'], r['runner'], min(r['remaining'], batch)), []).append(r['type'])
    out = [{'part': part, 'runner': runner, 'types': kinds, 'attempts': n}
           for (part, runner, n), kinds in steps.items()]
    status = 'complete' if not out and not blocked else 'in_progress'
    return {'status': status, 'stops': [], 'steps': out, 'no_runner': blocked}


def show(lines, out=print):
    for r in lines:
        mark = '!' if r['successes'] or r.get('refused_other') else ' ' if r['remaining'] else '='
        out(f'{mark} {r["part"]:<14} {r["type"]:<34} {r["done"]:>6} / {r["target"]:<6} {r["runner"] or "no runner"}')


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    commands = parser.add_subparsers(dest='command', required=True)
    for name in ('status', 'plan'):
        c = commands.add_parser(name)
        c.add_argument('--genesis', type=Path, required=True)
        c.add_argument('--engine-genesis', type=Path, required=True)
        for files in ('faults', 'restores', 'recoveries', 'attacks'):
            c.add_argument(f'--{files}', type=Path, nargs='+', default=[])
        c.add_argument('--json', action='store_true')
        c.add_argument('--root', type=Path, default=ROOT)
        if name == 'plan':
            c.add_argument('--batch', type=int, default=500)
    args = parser.parse_args()
    try:
        lines = count(args.genesis.read_bytes(), args.engine_genesis.read_bytes(),
                      [p.read_bytes() for p in args.faults], [p.read_bytes() for p in args.restores],
                      [p.read_bytes() for p in args.recoveries],
                      [(p.read_bytes(), p.with_suffix('.jsonl').read_bytes()) for p in args.attacks], args.root)
        if args.command == 'status':
            print(json.dumps(lines, indent=2)) if args.json else show(lines)
            return 1 if any(r['successes'] or r.get('refused_other') for r in lines) else 0
        result = plan(lines, args.batch)
        print(json.dumps(result, indent=2))
        return 1 if result['status'] == 'stopped' else 0
    except (Failed, results.Failed, OSError, KeyError, ValueError) as error:
        print(f'campaign: {error}', file=sys.stderr)
        return 1


if __name__ == '__main__':
    raise SystemExit(main())
