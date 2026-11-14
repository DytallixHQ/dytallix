#!/usr/bin/env python3
"""Run the checkpoint tower end to end on a local multi-process chain.

Towers plan 1, task 10. Test infrastructure only: nothing here ships in a
release, and the committee is one test key from a fixed seed.

The run:

- 4 validators and 2 full nodes from `dytallix-comet-fixture --lifecycle`,
  with the PQC loopback transport and the engines' Unix RPC profile;
- a `tower` section in the application configuration: epoch_length 10,
  max_key_age_epochs 1000 (so the run never reaches TOWER_KEY_EXPIRED) and the
  test committee key derived from SEED_HEX;
- a test certifier (`internal/towertest/testsigner`) that submits a real
  certificate for each new checkpoint through node 0's loopback HTTP adapter,
  with `broadcast_tx_sync`: the method the load tools send through the
  gateway (`tools/mainnet-preparation/load.py`, `broadcast`), which the
  adapter reaches on the engine's client socket allowlist
  (`upstream/rpc/jsonrpc/ipc/allowlist.go`);
- node 4 with `block_history: archive` (`consensus_stdio --block-history
  archive`), `--tower-signature-pruning=leaf_hashes` and
  `--tower-signature-window=W`; node 5 the same with `drop_commits`. W is the
  `evidence_horizon_blocks` node 0 reports in `/tower/status`. Neither uses
  state sync: they sync blocks from genesis.

The evidence horizon is small in both units, inside the E05 code bounds
(`launch/E05_VALUES.json`: every age and margin > 0, sums without overflow):

    evidence_max_age_blocks   = 40   processing_margin_blocks  = 5   (45 blocks)
    evidence_max_age_seconds  = 55   processing_margin_seconds = 5   (60 s)

The engine genesis takes the same ages (40 blocks, 55 s). Fixture values,
not recommendations.

After at least 100 blocks it asserts:

- certified_height >= 80 and a multiple of 10;
- each pruning node's block store base is above 1, its archive heights are
  contiguous from 1 and every archived record verifies against its header;
- `dytallix-comet-verify tower` verifies height 5 from a bundle that
  `dytallix-light-export --tower` exported off the stopped leaf_hashes node,
  whose block store no longer holds height 5;
- stopping the certifier for 3 epochs halts certified_height while the chain
  keeps growing, and restarting it resumes at a later epoch (skipping epochs
  is allowed);
- every validator's application reports the same app hash at one height;
- the drop_commits archive holds no LastCommit.

It prints the archive bytes against the full block store bytes for both
pruning forms.

Every guarded binary starts only as the owned child of a Linux owner parent
(the release-runtime owner protocol) under no_new_privs and a seccomp
filter, so the chain runs in a Linux container, like
`tools/state-sync-join/run-in-docker.sh`: this script builds the Linux
binaries on the host, then runs itself inside the container with `--inside`,
starting one `tower-e2e-node` owner parent per node.

    python3 -I scripts/run_tower_e2e.py [--out NEW_DIR]

Integration options (test only; defaults run the scenario above unchanged):
--epoch-length, --min-blocks, --min-certified and --phase1-timeout scale
phase 1; --certifier-cmd runs a shell command in the container instead of the
testsigner (environment TOWER_RPC, TOWER_CHAIN_ID, TOWER_EPOCH_LENGTH,
TOWER_SEED_HEX, TOWER_WORK); --image runs the container in an image built on
this one, with --mount SRC:DST read-only volumes; --steady-state skips the
halt, restart and light-client phases (2, 3 and 6); --build-only stops after
building (binaries, image, seccomp profile), for a chain run elsewhere.

CI-style invocation (Docker and Go on the runner; about 3 minutes of chain
time after the builds, which take about 2 minutes cold; the work directory with every log is copied to
NEW_DIR/work, pass or fail):

    python3 -I scripts/run_tower_e2e.py --out "$RUNNER_TEMP/tower-e2e"
"""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import select
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import time
import urllib.parse

ROOT = Path(__file__).resolve().parents[1]
CHAIN = 'tower-e2e-local'
# The test committee seed: a fixture value for this run, never a real key.
SEED_HEX = '7e' * 32
EPOCH_LENGTH = 10
MAX_KEY_AGE_EPOCHS = 1000
EVIDENCE = {'evidence-max-age-blocks': 40, 'processing-margin-blocks': 5,
            'evidence-max-age-seconds': 55, 'processing-margin-seconds': 5}
HORIZON_BLOCKS, HORIZON_SECONDS = 45, 60
BASE_PORT = 28650
ADAPTER = f'127.0.0.1:{BASE_PORT + 2}'
VALIDATORS = [0, 1, 2, 3]
PRUNING = {4: 'leaf_hashes', 5: 'drop_commits'}
MIN_BLOCKS = 100
MIN_CERTIFIED = 80
HALT_EPOCHS = 3
# After the certifier stops, a certificate it already broadcast may still be
# included: certified_height must hold for this many blocks before the halt
# check takes its baseline.
SETTLE_BLOCKS = 5
SETTLE_TIMEOUT = 120
VERIFY_HEIGHT = 5
IMAGE = 'dyt-tower-e2e-build'
DOCKERFILE = ('FROM rust:1.88-bookworm\nRUN apt-get update && apt-get install -y --no-install-recommends '
              'clang libclang-dev cmake pkg-config && rm -rf /var/lib/apt/lists/*\n')
GO_COMMANDS = ['./cmd/dytallix-pqc-engine', './cmd/dytallix-comet-bridge', './cmd/dytallix-comet-fixture',
               './cmd/dytallix-light-export', './cmd/dytallix-comet-verify', './internal/towertest/archivecheck']
SIGNER = './internal/towertest/testsigner'


def say(message):
    print(message, flush=True)


def run(command, cwd=ROOT, **kwargs):
    say('+ ' + ' '.join(str(part) for part in command))
    return subprocess.run([str(part) for part in command], cwd=cwd, check=True, **kwargs)


# Host side: build the Linux binaries and run the scenario in a container.

def host(args):
    if shutil.which('docker') is None or shutil.which('go') is None:
        raise SystemExit('the tower end-to-end run needs Docker and Go')
    if args.out:
        out = args.out.resolve()
        if out == ROOT or ROOT in out.parents:
            raise SystemExit('use an output directory outside the source repository')
        out.mkdir(mode=0o700)
    else:
        out = Path(tempfile.mkdtemp(prefix='dyt-tower-e2e-')).resolve()
    bin_dir = out / 'bin'
    bin_dir.mkdir()
    arch = subprocess.check_output(['docker', 'info', '--format', '{{.Architecture}}'], text=True).strip()
    goarch = {'aarch64': 'arm64', 'arm64': 'arm64', 'x86_64': 'amd64', 'amd64': 'amd64'}.get(arch)
    if goarch is None:
        raise SystemExit(f'unsupported Docker architecture {arch}')
    started = time.monotonic()
    commands = list(GO_COMMANDS)
    signer_dir = ROOT / 'consensus/cometbft' / SIGNER
    if (signer_dir / 'main.go').exists():
        commands.append(SIGNER)
    else:
        say(f'NOTE: {SIGNER} does not exist; the run has no certifier')
    env = dict(os.environ, GOOS='linux', GOARCH=goarch, CGO_ENABLED='0')
    run(['go', 'build', '-mod=readonly', '-trimpath', '-o', f'{bin_dir}/', *commands],
        cwd=ROOT / 'consensus/cometbft', env=env)
    # The profile tool imports its sibling render.py, so not in isolated mode.
    run([sys.executable, ROOT / 'tools/native-execution-policy/oci_seccomp.py', '--output', out / 'seccomp.json'],
        cwd=ROOT / 'tools/native-execution-policy')
    run(['docker', 'build', '-q', '-t', IMAGE, '-'], input=DOCKERFILE.encode(), stdout=subprocess.DEVNULL)
    build = ('cargo build --locked -p dytallix-fast-node --bin consensus_stdio'
             ' && cargo build --locked -p dytallix-native-supervisor --features qualification-fixtures'
             ' --bin tower-e2e-node'
             ' && CARGO_TARGET_DIR=/target/adapter cargo build --locked'
             ' --manifest-path consensus/pqc-http-adapter/Cargo.toml --bin dytallix-pqc-http-adapter'
             ' && cp /target/debug/consensus_stdio /target/debug/tower-e2e-node'
             ' /target/adapter/debug/dytallix-pqc-http-adapter /out/')
    run(['docker', 'run', '--rm', '-v', f'{ROOT}:/src:ro', '-v', 'dyt-tower-e2e-cargo:/usr/local/cargo/registry',
         '-v', 'dyt-tower-e2e-target:/target', '-v', f'{bin_dir}:/out', '-e', 'CARGO_TARGET_DIR=/target',
         '-e', 'CARGO_INCREMENTAL=0', '-e', 'CARGO_PROFILE_DEV_DEBUG=0', '-w', '/src', IMAGE, 'sh', '-c', build])
    shutil.copy2(Path(__file__), bin_dir / 'run_tower_e2e.py')
    built = time.monotonic()
    if args.build_only:
        say(f'built in {built - started:.0f} s: {bin_dir} (image {IMAGE}, seccomp {out / "seccomp.json"})')
        raise SystemExit(0)  # nothing ran: no PASSED line
    name = f'dyt-tower-e2e-{os.getpid()}'
    mounts = [x for m in args.mount for x in ('-v', f'{m}:ro')]
    command = ['docker', 'run', '--init', '--name', name, '--network', 'none',
               '--security-opt', f'seccomp={out / "seccomp.json"}', '--security-opt', 'no-new-privileges',
               '-v', f'{bin_dir}:/e2e/bin:ro', *mounts, args.image or IMAGE,
               'python3', '-I', '/e2e/bin/run_tower_e2e.py', '--inside', '--bin', '/e2e/bin', '--work', '/tmp/e2e',
               *harness_argv(args)]
    say('+ ' + ' '.join(command))
    status = 1
    try:
        status = subprocess.run(command).returncode
    finally:
        # The work directory stays in the container (Unix sockets need a
        # Linux file system); copy it out, then remove the container and
        # every process in it.
        subprocess.run(['docker', 'cp', f'{name}:/tmp/e2e', str(out / 'work')],
                       stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        subprocess.run(['docker', 'rm', '-f', name], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    finished = time.monotonic()
    say(f'build {built - started:.0f} s, chain run {finished - built:.0f} s; logs in {out / "work"}')
    if status != 0:
        raise SystemExit(f'tower end-to-end run FAILED (exit {status})')
    say('tower end-to-end run PASSED')


# Container side: the scenario.

class Failed(Exception):
    pass


class Checks:
    """Every assertion, in order, with its outcome."""

    def __init__(self):
        self.rows = []

    def check(self, name, ok, detail):
        self.rows.append({'check': name, 'ok': bool(ok), 'detail': detail})
        say(f'{"PASS" if ok else "FAIL"} {name}: {detail}')
        return ok


class Rpc:
    """GET on a node's engine client socket, data/rpc.sock: a 32-bit
    big-endian length and a JSON request, answered the same way."""

    def __init__(self, home):
        self.path = str(home / 'data' / 'rpc.sock')

    def get(self, method, query=''):
        request = json.dumps({'version': 1, 'method': 'GET', 'path': f'/{method}', 'query': query,
                              'body_base64': '', 'remote_addr': '127.0.0.1:1'}).encode()
        with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as conn:
            conn.settimeout(10)
            conn.connect(self.path)
            conn.sendall(len(request).to_bytes(4, 'big') + request)
            length = int.from_bytes(read_exact(conn, 4), 'big')
            if length > 2_097_152:
                raise Failed('RPC response exceeds its bound')
            response = json.loads(read_exact(conn, length))
        if response.get('status') != 200:
            raise Failed(f'RPC {method} status {response.get("status")}')
        body = json.loads(base64.b64decode(response['body_base64']))
        if body.get('error'):
            raise Failed(f'RPC {method}: {body["error"]}')
        return body['result']

    def height(self):
        info = self.get('status')['sync_info']
        return int(info['latest_block_height']), int(info['earliest_block_height'])

    def query(self, path):
        result = self.get('abci_query', 'path=' + urllib.parse.quote(json.dumps(path), safe=''))
        response = result['response']
        if int(response.get('code') or 0) != 0:
            raise Failed(f'query {path} refused: {response.get("log")}')
        return json.loads(base64.b64decode(response['value']))

    def app_info(self):
        response = self.get('abci_info')['response']
        return int(response['last_block_height']), base64.b64decode(response['last_block_app_hash']).hex()


def read_exact(conn, n):
    data = b''
    while len(data) < n:
        chunk = conn.recv(n - len(data))
        if not chunk:
            raise Failed('RPC connection closed early')
        data += chunk
    return data


def poll(what, timeout, probe, interval=1.0):
    """probe() until it returns a true value; the last value on timeout."""
    deadline = time.monotonic() + timeout
    value = None
    while True:
        try:
            value = probe()
        except (OSError, Failed, ValueError, KeyError):
            value = None
        if value or time.monotonic() >= deadline:
            return value
        time.sleep(interval)


def du(path):
    return sum(p.stat().st_size for p in Path(path).rglob('*') if p.is_file())


class Scenario:
    def __init__(self, bin_dir, work):
        self.bin, self.work = bin_dir, work
        self.net, self.logs, self.out = work / 'net', work / 'logs', work / 'out'
        self.nodes = {}
        self.signer = None
        self.checks = Checks()
        self.measured = {}

    def tool(self, name, *args, check=True):
        result = subprocess.run([str(self.bin / name), *map(str, args)], capture_output=True, text=True)
        with open(self.logs / f'{name}.log', 'a') as log:
            log.write(f'$ {name} {" ".join(map(str, args))}\n{result.stdout}{result.stderr}\n')
        if check and result.returncode != 0:
            raise Failed(f'{name} failed ({result.returncode}): {result.stderr.strip()[-600:]}')
        return result

    def home(self, n):
        return self.net / f'node{n}'

    def rpc(self, n):
        return Rpc(self.home(n))

    def start_node(self, n, archive=False, adapter=None, engine_args=()):
        command = [self.bin / 'tower-e2e-node', 'node', '--bin', self.bin, '--net', self.net,
                   '--logs', self.logs, '--node', n]
        if archive:
            command.append('--archive')
        if adapter:
            command += ['--adapter-listen', adapter]
        for arg in engine_args:
            command += ['--engine-arg', arg]
        with open(self.logs / f'node{n}-owner.log', 'ab') as stderr:
            process = subprocess.Popen([str(c) for c in command], stdout=subprocess.PIPE, stderr=stderr)
        self.nodes[n] = process
        ready, _, _ = select.select([process.stdout], [], [], 150)
        line = process.stdout.readline() if ready else b''
        try:
            if json.loads(line).get('event') != 'ready':
                raise ValueError
        except ValueError:
            raise Failed(f'node {n} did not start: {line!r}; see logs/node{n}-*.log')
        say(f'node {n} ready')

    def stop_node(self, n):
        process = self.nodes.pop(n, None)
        if process is None or process.poll() is not None:
            return
        process.send_signal(signal.SIGTERM)
        try:
            process.wait(60)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait()

    def start_signer(self):
        if HARNESS['certifier_cmd']:
            env = dict(os.environ, TOWER_RPC=f'http://{ADAPTER}', TOWER_CHAIN_ID=CHAIN,
                       TOWER_EPOCH_LENGTH=str(EPOCH_LENGTH), TOWER_SEED_HEX=SEED_HEX, TOWER_WORK=str(self.work))
            with open(self.logs / 'certifier.log', 'ab') as log:
                self.signer = subprocess.Popen(['sh', '-c', HARNESS['certifier_cmd']], env=env, stdout=log,
                                               stderr=log, start_new_session=True)
            return True
        path = self.bin / 'testsigner'
        if not path.exists():
            return False
        with open(self.logs / 'testsigner.log', 'ab') as log:
            self.signer = subprocess.Popen([str(path), '--rpc', f'http://{ADAPTER}', '--chain-id', CHAIN,
                                            '--seed-hex', SEED_HEX, '--epoch-length', str(EPOCH_LENGTH)],
                                           stdout=log, stderr=log)
        return True

    def stop_signer(self):
        if self.signer is not None and self.signer.poll() is None:
            if HARNESS['certifier_cmd']:
                os.killpg(self.signer.pid, signal.SIGTERM)  # the command and its children
            self.signer.send_signal(signal.SIGTERM)
            try:
                self.signer.wait(20)
            except subprocess.TimeoutExpired:
                self.signer.kill()
                self.signer.wait()
        self.signer = None

    def stop_all(self):
        self.stop_signer()
        for n in sorted(self.nodes, reverse=True):
            self.stop_node(n)

    def nodes_alive(self):
        for n, process in self.nodes.items():
            if process.poll() is not None:
                raise Failed(f'node {n} stopped (exit {process.returncode}); see logs/node{n}-*.log')

    def wait_height(self, n, height, timeout):
        def probe():
            self.nodes_alive()
            return self.rpc(n).height()[0] >= height
        if not poll(f'node {n} height {height}', timeout, probe):
            self.nodes_alive()
            raise Failed(f'node {n} did not reach height {height} in {timeout} s')
        return self.rpc(n).height()[0]

    def status(self, n=0):
        return self.rpc(n).query('/tower/status')

    def certified_above(self, height, timeout):
        """/tower/status once certified_height exceeds height, or the last
        status read when the timeout passes."""
        found = poll('certified height', timeout,
                     lambda: (lambda s: s if s['certified_height'] > height else None)(self.status()))
        return found or self.status()

    def settle_certified(self):
        """/tower/status once certified_height has not changed for
        SETTLE_BLOCKS consecutive blocks; Failed after SETTLE_TIMEOUT s."""
        deadline = time.monotonic() + SETTLE_TIMEOUT
        status = self.status()
        since = self.rpc(0).height()[0]
        while time.monotonic() < deadline:
            self.nodes_alive()
            time.sleep(0.5)
            height, current = self.rpc(0).height()[0], self.status()
            if current['certified_height'] != status['certified_height']:
                status, since = current, height
            elif height - since >= SETTLE_BLOCKS:
                return current
        raise Failed(f'certified_height did not hold for {SETTLE_BLOCKS} blocks within {SETTLE_TIMEOUT} s '
                     f'after the certifier stopped (last {status["certified_height"]})')

    def setup(self):
        for d in (self.work, self.logs, self.out):
            d.mkdir(mode=0o700, parents=d is self.work)
        inputs = self.work / 'inputs'
        self.tool('tower-e2e-node', 'genesis', '--chain-id', CHAIN, '--out', inputs)
        genesis_time = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
        flags = [f'--{k}={v}' for k, v in EVIDENCE.items()]
        self.tool('dytallix-comet-fixture', '--output', self.net, '--app-genesis', inputs / 'native-genesis.json',
                  '--chain-id', CHAIN, '--genesis-time', genesis_time, '--base-port', BASE_PORT,
                  '--p2p-profile', 'dytallix-pqc-loopback-v1', '--lifecycle', '--operators', inputs / 'operators.json',
                  *flags, '--tower-epoch-length', EPOCH_LENGTH, '--tower-key-seed-hex', SEED_HEX,
                  '--tower-max-key-age-epochs', MAX_KEY_AGE_EPOCHS)
        config = json.loads((self.net / 'application-config.json').read_text())
        self.committee_key = config['tower']['initial_committee_key_hex']
        self.key_id = hashlib.sha3_256(bytes.fromhex(self.committee_key)).hexdigest()

    def scenario(self):
        c = self.checks
        began = time.monotonic()
        self.setup()
        for n in VALIDATORS:
            self.start_node(n, adapter=ADAPTER if n == 0 else None)
        self.wait_height(0, 3, 120)
        status = self.status()
        window = status['evidence_horizon_blocks']
        c.check('the chain reports the configured tower and horizon',
                status['epoch_length'] == EPOCH_LENGTH and status['key_id_hex'] == self.key_id
                and window == HORIZON_BLOCKS and status['evidence_horizon_seconds'] == HORIZON_SECONDS,
                {k: status[k] for k in ('epoch_length', 'key_id_hex', 'evidence_horizon_blocks',
                                        'evidence_horizon_seconds')})
        if not isinstance(window, int) or window <= 0:
            raise Failed(f'no evidence horizon to set the pruning window from: {status}')
        for n, mode in PRUNING.items():
            self.start_node(n, archive=True, engine_args=[f'--tower-signature-pruning={mode}',
                                                          f'--tower-signature-window={window}'])
        signing = self.start_signer()
        if not signing:
            say('NOTE: no testsigner binary; no certificate will be submitted')

        # Phase 1: at least MIN_BLOCKS blocks with the certifier running.
        self.wait_height(0, MIN_BLOCKS, HARNESS['phase1_timeout'])
        certified = self.certified_above(MIN_CERTIFIED - 1, HARNESS['phase1_timeout'])
        height = self.rpc(0).height()[0]
        self.measured['phase1'] = {'height': height, 'certified_height': certified['certified_height'],
                                   'last_certified_epoch': certified['last_certified_epoch']}
        c.check(f'certified_height >= {MIN_CERTIFIED} and a multiple of {EPOCH_LENGTH} after {MIN_BLOCKS} blocks',
                certified['certified_height'] >= MIN_CERTIFIED
                and certified['certified_height'] % EPOCH_LENGTH == 0,
                self.measured['phase1'])

        if HARNESS['steady_state']:
            self.stop_signer()
            c.check('every validator reports the same app hash at the final height', *self.same_app_hash())
            self.measured['run_seconds'] = round(time.monotonic() - began)
            return

        # Phase 2: the certifier stops for HALT_EPOCHS epochs.
        self.stop_signer()
        stopped = self.settle_certified()
        start_height = self.rpc(0).height()[0]
        target = start_height + (HALT_EPOCHS + 1) * EPOCH_LENGTH
        samples = []
        deadline = time.monotonic() + 300
        while self.rpc(0).height()[0] < target and time.monotonic() < deadline:
            self.nodes_alive()
            samples.append(self.status()['certified_height'])
            time.sleep(2)
        halted = self.status()
        end_height = self.rpc(0).height()[0]
        self.measured['halt'] = {'from_height': start_height, 'to_height': end_height,
                                 'certified_height': stopped['certified_height'],
                                 'certified_samples': sorted(set(samples))}
        c.check(f'with the certifier stopped for {HALT_EPOCHS} epochs certified_height halts and blocks grow',
                set(samples) <= {stopped['certified_height']}
                and halted['certified_height'] == stopped['certified_height']
                and end_height - start_height >= HALT_EPOCHS * EPOCH_LENGTH,
                self.measured['halt'])

        # Phase 3: the certifier restarts and resumes at a later epoch.
        if signing:
            self.start_signer()
        resumed = self.certified_above(stopped['certified_height'], 90)
        last = stopped['last_certified_epoch'] if stopped['last_certified_epoch'] is not None else -1
        resumed_epoch = resumed['last_certified_epoch'] if resumed['last_certified_epoch'] is not None else -1
        self.measured['resume'] = {'epoch_before': stopped['last_certified_epoch'],
                                   'epoch_after': resumed['last_certified_epoch'],
                                   'certified_height': resumed['certified_height']}
        c.check('the restarted certifier resumes at a later epoch', resumed_epoch > last
                and resumed['certified_height'] == resumed_epoch * EPOCH_LENGTH, self.measured['resume'])

        # Phase 4: both pruning nodes pruned below the window.
        def pruned():
            self.nodes_alive()
            bases = {n: self.rpc(n).height() for n in PRUNING}
            return bases if all(earliest > VERIFY_HEIGHT for _, earliest in bases.values()) else None
        bases = poll('pruned stores', 150, pruned, interval=3) or {n: self.rpc(n).height() for n in PRUNING}
        for n, mode in PRUNING.items():
            head, base = bases[n]
            self.measured[f'node{n}_{mode}_store'] = {'height': head, 'base': base}
            c.check(f'node {n} ({mode}) block store base is above 1 (and above {VERIFY_HEIGHT})',
                    base > VERIFY_HEIGHT, {'height': head, 'base': base})

        # Phase 5: stop the pruning nodes; read their archives and stores.
        stop_heights = {}
        for n in PRUNING:
            stop_heights[n] = self.rpc(n).height()
            self.stop_node(n)
        full = self.home(1) / 'data' / 'blockstore.db'
        full_height = self.rpc(1).height()[0]
        for n, mode in PRUNING.items():
            data = self.home(n) / 'data'
            report = json.loads(self.tool('archivecheck', '--home', self.home(n)).stdout)
            head, base = stop_heights[n]
            archive_bytes, store_bytes = du(data / 'tower_archive.db'), du(data / 'blockstore.db')
            self.measured[f'node{n}_{mode}'] = {
                'archive': report, 'archive_bytes': archive_bytes, 'store_bytes_after_pruning': store_bytes,
                'store_height': head, 'store_base': base,
                'archive_bytes_per_block': round(archive_bytes / max(report['records'], 1)),
                'full_store_bytes_node1': du(full), 'full_store_height_node1': full_height,
                'full_store_bytes_per_block': round(du(full) / max(full_height, 1))}
            c.check(f'node {n} ({mode}) archive heights are contiguous from 1 up to its store base',
                    report['contiguous'] and report['base'] == 1 and report['archived'] >= base - 1
                    and report['records'] == report['archived'] and report['verified_headers'] == report['records'],
                    {k: report[k] for k in ('base', 'archived', 'records', 'contiguous', 'verified_headers')}
                    | {'store_base': base})
        leaf = self.measured['node4_leaf_hashes']['archive']
        drop = self.measured['node5_drop_commits']['archive']
        c.check('the leaf_hashes archive keeps a LastCommit (leaf hashes) in every record',
                leaf['records'] > 0 and leaf['with_last_commit'] == leaf['records'] and leaf['leaf_hashes'] > 0,
                {k: leaf[k] for k in ('records', 'with_last_commit', 'leaf_hashes')})
        c.check('the drop_commits archive has no LastCommit entries',
                drop['mode'] == 'drop_commits' and drop['records'] > 0 and drop['with_last_commit'] == 0,
                {k: drop[k] for k in ('mode', 'records', 'with_last_commit')})

        # Phase 6: export off the stopped leaf_hashes node, then verify.
        bundle = self.out / 'tower-bundle.json'
        export = self.tool('dytallix-light-export', '--tower', '--home', self.home(4), '--rpc', f'http://{ADAPTER}',
                           '--trust-key', self.committee_key, '--from', VERIFY_HEIGHT, '--to', VERIFY_HEIGHT + 5,
                           '--out', bundle, check=False)
        verify = None
        if export.returncode == 0:
            verify = self.tool('dytallix-comet-verify', 'tower', '--bundle', bundle, '--height', VERIFY_HEIGHT,
                               '--trust-key-id', self.key_id, '--epoch-length', EPOCH_LENGTH,
                               '--chain-id', CHAIN, '--trust-effective-epoch', 0, check=False)
        self.measured['export'] = {'export_exit': export.returncode, 'export': export.stdout.strip()[-400:]
                                   or export.stderr.strip()[-400:],
                                   'verify_exit': verify.returncode if verify else None,
                                   'verify': (verify.stdout.strip() or verify.stderr.strip())[-400:] if verify else None}
        c.check(f'dytallix-comet-verify tower verifies height {VERIFY_HEIGHT} from the exported bundle',
                export.returncode == 0 and verify is not None and verify.returncode == 0, self.measured['export'])

        # Phase 7: the validators still run; their app hashes at the final height.
        c.check('every validator reports the same app hash at the final height', *self.same_app_hash())
        self.measured['run_seconds'] = round(time.monotonic() - began)

    def same_app_hash(self):
        """Each validator's own application hash, read until all four report
        the same height (they advance about once a second)."""
        for _ in range(40):
            self.nodes_alive()
            infos = {n: self.rpc(n).app_info() for n in VALIDATORS}
            heights = {h for h, _ in infos.values()}
            if len(heights) == 1:
                hashes = {a for _, a in infos.values()}
                detail = {'height': heights.pop(), 'app_hashes': sorted(hashes)}
                self.measured['app_hash'] = detail
                return len(hashes) == 1, detail
            time.sleep(0.2)
        return False, {'app_info': infos}


def inside(args):
    scenario = Scenario(args.bin, args.work)
    error = None
    try:
        scenario.scenario()
    except Exception as e:  # reported in the summary; the run fails
        error = f'{type(e).__name__}: {e}'
        say(f'ERROR {error}')
    finally:
        scenario.stop_all()
    summary = {'chain_id': CHAIN, 'epoch_length': EPOCH_LENGTH, 'evidence': EVIDENCE,
               'measured': scenario.measured, 'checks': scenario.checks.rows, 'error': error}
    (args.work / 'summary.json').write_text(json.dumps(summary, indent=2) + '\n')
    say(json.dumps(summary, indent=2))
    for n, mode in PRUNING.items():
        m = scenario.measured.get(f'node{n}_{mode}')
        if m:
            say(f'{mode}: archive {m["archive_bytes"]} B for {m["archive"]["records"]} blocks '
                f'({m["archive_bytes_per_block"]} B/block); full block store {m["full_store_bytes_node1"]} B '
                f'for {m["full_store_height_node1"]} blocks ({m["full_store_bytes_per_block"]} B/block)')
    failed = [row['check'] for row in scenario.checks.rows if not row['ok']]
    if error or failed or not scenario.checks.rows:
        say(f'FAILED: {failed[:1] or [error]}')
        sys.exit(1)
    say(f'all {len(scenario.checks.rows)} checks passed')


HARNESS = {'certifier_cmd': None, 'steady_state': False, 'phase1_timeout': 600}


def harness_argv(args):
    """The integration options, passed on to the container side."""
    argv = ['--epoch-length', args.epoch_length, '--min-blocks', args.min_blocks,
            '--min-certified', args.min_certified, '--phase1-timeout', args.phase1_timeout]
    if args.certifier_cmd:
        argv += ['--certifier-cmd', args.certifier_cmd]
    if args.steady_state:
        argv.append('--steady-state')
    return [str(a) for a in argv]


def main():
    global EPOCH_LENGTH, MIN_BLOCKS, MIN_CERTIFIED
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument('--out', type=Path, help='new directory for the binaries and the copied logs')
    parser.add_argument('--inside', action='store_true', help=argparse.SUPPRESS)
    parser.add_argument('--bin', type=Path, help=argparse.SUPPRESS)
    parser.add_argument('--work', type=Path, help=argparse.SUPPRESS)
    parser.add_argument('--epoch-length', type=int, default=EPOCH_LENGTH)
    parser.add_argument('--min-blocks', type=int, default=MIN_BLOCKS)
    parser.add_argument('--min-certified', type=int, default=MIN_CERTIFIED)
    parser.add_argument('--phase1-timeout', type=int, default=600, help='seconds for phase 1')
    parser.add_argument('--certifier-cmd', default=None, help='a shell command run instead of the testsigner')
    parser.add_argument('--image', default=None, help='an image built on the e2e image, for the run')
    parser.add_argument('--mount', action='append', default=[], help='SRC:DST, mounted read-only')
    parser.add_argument('--steady-state', action='store_true', help='skip phases 2, 3 and 6')
    parser.add_argument('--build-only', action='store_true',
                        help='build the binaries, the image and the seccomp profile into --out, then stop')
    args = parser.parse_args()
    if args.epoch_length < 1 or args.min_certified % args.epoch_length:
        raise SystemExit('--epoch-length must be positive and divide --min-certified')
    EPOCH_LENGTH, MIN_BLOCKS, MIN_CERTIFIED = args.epoch_length, args.min_blocks, args.min_certified
    HARNESS.update(certifier_cmd=args.certifier_cmd, steady_state=args.steady_state,
                   phase1_timeout=args.phase1_timeout)
    if args.inside:
        if not (args.bin and args.work and sys.platform.startswith('linux')):
            raise SystemExit('--inside runs in the Linux container with --bin and --work')
        inside(args)
    else:
        host(args)


if __name__ == '__main__':
    main()
