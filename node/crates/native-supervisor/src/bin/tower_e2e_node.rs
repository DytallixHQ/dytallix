//! Owner parent of one local node for the checkpoint tower end-to-end run
//! (`scripts/run_tower_e2e.py`, Towers plan 1, task 10). Linux only; a
//! qualification fixture, not a service, never in a release.
//!
//! The guarded binaries start only as owned children of a process-leader
//! owner (the release-runtime owner protocol), so the Python driver runs one
//! of these per node. It starts the node's application, bridge, engine and,
//! optionally, the loopback HTTP adapter the way `state-sync-join` does,
//! prints one ready line, and stops them in reverse order on SIGTERM or
//! SIGINT. It exits non-zero if any child stops on its own.
//!
//! ```text
//! tower-e2e-node genesis --chain-id ID --out NEW_DIR
//! tower-e2e-node node --bin DIR --net DIR --logs DIR --node N [--archive]
//!     [--adapter-listen 127.0.0.1:PORT] [--engine-arg ARG]...
//! ```
//!
//! `genesis` writes `native-genesis.json` (compact, for
//! `dytallix-comet-fixture --app-genesis`) and `operators.json` (for
//! `--lifecycle --operators`): four validators bonded by one funded owner who
//! is also the approved operator of validator-0 to validator-4.
//!
//! Run it where no_new_privs and a seccomp filter are already applied; each
//! child's guard requires both.

#[cfg(not(target_os = "linux"))]
fn main() {
    eprintln!("tower-e2e-node runs only on Linux");
    std::process::exit(2);
}

#[cfg(target_os = "linux")]
fn main() -> std::process::ExitCode {
    match linux::run() {
        Ok(()) => std::process::ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("tower-e2e-node failed: {error:#}");
            std::process::ExitCode::FAILURE
        }
    }
}

#[cfg(target_os = "linux")]
mod linux {
    use anyhow::{bail, ensure, Context, Result};
    use dytallix_release_runtime::ownership::{self, Bootstrap, OwnerThread, Role};
    use serde_json::{json, Value};
    use sha2::{Digest, Sha512};
    use std::fs::{self, File, OpenOptions};
    use std::io::Write;
    use std::net::{SocketAddr, TcpStream};
    use std::os::fd::{AsRawFd, FromRawFd, OwnedFd, RawFd};
    use std::os::unix::fs::{DirBuilderExt, OpenOptionsExt};
    use std::os::unix::process::CommandExt;
    use std::path::{Path, PathBuf};
    use std::process::{Child, Command, Stdio};
    use std::sync::atomic::{AtomicBool, Ordering};
    use std::time::{Duration, Instant};

    const STEP_TIMEOUT: Duration = Duration::from_secs(120);
    const ADAPTER_PROFILE: &str = "dytallix-pqc-http-local-v1";

    static STOP: AtomicBool = AtomicBool::new(false);
    extern "C" fn on_signal(_: libc::c_int) {
        STOP.store(true, Ordering::SeqCst);
    }

    pub fn run() -> Result<()> {
        let args: Vec<String> = std::env::args().skip(1).collect();
        match args.first().map(String::as_str) {
            Some("genesis") => genesis(&args[1..]),
            Some("node") => node(&args[1..]),
            _ => bail!("usage: tower-e2e-node genesis|node ..."),
        }
    }

    fn flag_pairs(args: &[String]) -> Result<Vec<(String, String)>> {
        let mut out = Vec::new();
        let mut it = args.iter();
        while let Some(flag) = it.next() {
            if flag == "--archive" {
                out.push((flag.clone(), String::new()));
                continue;
            }
            let value = it.next().with_context(|| format!("{flag} takes a value"))?;
            out.push((flag.clone(), value.clone()));
        }
        Ok(out)
    }

    fn private_file(path: &Path, data: &[u8]) -> Result<()> {
        let mut file = OpenOptions::new()
            .write(true)
            .create_new(true)
            .mode(0o600)
            .open(path)
            .with_context(|| format!("Create {}", path.display()))?;
        file.write_all(data)?;
        Ok(file.sync_all()?)
    }

    /// The fixture's native genesis: as `state-sync-join`'s, with the one
    /// owner also approved as every validator's operator, and room in the
    /// reward set for the lifecycle fixture's active-set bound of 8.
    fn genesis(args: &[String]) -> Result<()> {
        use dytallix_fast_node::crypto::{ActivePQC, PQC};
        let (mut chain, mut out) = (None, None);
        for (flag, value) in flag_pairs(args)? {
            match flag.as_str() {
                "--chain-id" => chain = Some(value),
                "--out" => out = Some(PathBuf::from(value)),
                _ => bail!("usage: tower-e2e-node genesis --chain-id ID --out NEW_DIR"),
            }
        }
        let (chain, out) = (chain.context("--chain-id")?, out.context("--out")?);
        ensure!(out.is_absolute(), "--out must be absolute");
        fs::DirBuilder::new().mode(0o700).create(&out)?;
        let (_, public) = ActivePQC::keypair();
        let owner = dytallix_fast_node::addr::initial_address(
            dytallix_fast_node::addr::AddressNetwork::Development,
            &chain,
            dytallix_fast_node::addr::OriginKeyAlgorithm::MlDsa65,
            &public,
        )?;
        let validators: Vec<Value> = (0..4)
            .map(|i| json!({"address": format!("validator-{i}"), "active": true, "jailed": false}))
            .collect();
        let positions: Vec<Value> = (0..4)
            .map(|i| json!({"owner": owner, "validator": format!("validator-{i}"), "amount_udgt": "100"}))
            .collect();
        let native = serde_json::to_vec(&json!({
            "chain_id": chain,
            "accounts": [{"address": owner,
                "balances": {"udgt": "1000", "udrt": "1000000"},
                "vesting": {"kind": "unlocked"}}],
            "staking": {"delegations": [{"delegator": owner, "amount_udgt": "400"}]},
            "reward_v2": {"version": 2, "activation_height": 1, "decimals": 6,
                "profile": "development", "max_validators": 8, "max_positions": 8,
                "validators": validators, "positions": positions},
            "adaptive_issuance": {"version": 1, "profile": "development", "decimals": 6,
                "epoch_blocks": 2, "initial_epoch_budget_udrt": "1001", "max_recorded_epochs": 8,
                "controller": {"target_ppm": 500000, "shock_threshold_ppm": 100000,
                    "volatility_threshold_ppm": 1000000, "window_samples": 2,
                    "integral_min": -2000000, "integral_max": 2000000,
                    "soft": {"proportional": 0, "integral": 0, "derivative": 0},
                    "hard": {"proportional": 0, "integral": 0, "derivative": 0},
                    "base_udrt": 1001, "min_udrt": 1001, "max_udrt": 1001}}
        }))?;
        let operators: serde_json::Map<String, Value> = (0..5)
            .map(|i| (format!("validator-{i}"), json!(owner)))
            .collect();
        private_file(&out.join("native-genesis.json"), &native)?;
        private_file(
            &out.join("operators.json"),
            &serde_json::to_vec(&operators)?,
        )?;
        Ok(())
    }

    /// Each child's guard requires both; this parent only checks them.
    fn check_confinement() -> Result<()> {
        let status = fs::read_to_string("/proc/self/status")?;
        let field = |name: &str| {
            status
                .lines()
                .find_map(|line| line.strip_prefix(name))
                .map(str::trim)
                .unwrap_or("")
                .to_owned()
        };
        ensure!(
            field("NoNewPrivs:") == "1" && field("Seccomp:") == "2",
            "Run under no_new_privs and a seccomp filter (NoNewPrivs {}, Seccomp {})",
            field("NoNewPrivs:"),
            field("Seccomp:")
        );
        Ok(())
    }

    fn pipe() -> Result<(OwnedFd, OwnedFd)> {
        let mut fds = [-1; 2];
        ensure!(
            unsafe { libc::pipe2(fds.as_mut_ptr(), libc::O_CLOEXEC) } == 0,
            "pipe2 failed"
        );
        Ok(unsafe { (OwnedFd::from_raw_fd(fds[0]), OwnedFd::from_raw_fd(fds[1])) })
    }

    /// A close-on-exec duplicate above the descriptors a child receives.
    fn high(fd: RawFd) -> Result<OwnedFd> {
        let copy = unsafe { libc::fcntl(fd, libc::F_DUPFD_CLOEXEC, 16) };
        ensure!(copy >= 0, "fcntl duplicate failed");
        Ok(unsafe { OwnedFd::from_raw_fd(copy) })
    }

    fn context() -> ([u8; 64], String) {
        let digest: [u8; 64] = Sha512::digest(b"dytallix-tower-e2e-qualification").into();
        (digest, hex::encode(digest))
    }

    /// Spawn one owned child: nothing inherited but its standard streams,
    /// the ownership descriptors and, for the bridge, the application pipes
    /// at 3 and 4. Returns after the child's guard admitted it.
    fn spawn_owned(
        owner: &OwnerThread,
        role: Role,
        mut command: Command,
        channel: Option<(RawFd, RawFd)>,
    ) -> Result<Child> {
        unsafe {
            command.pre_exec(move || {
                if libc::syscall(libc::SYS_close_range, 3u32, u32::MAX, 4u32) != 0 {
                    return Err(std::io::Error::last_os_error());
                }
                if let Some((input, output)) = channel {
                    if libc::dup2(input, 3) != 3 || libc::dup2(output, 4) != 4 {
                        return Err(std::io::Error::last_os_error());
                    }
                }
                Ok(())
            });
        }
        let (digest, _) = context();
        let deadline = ownership::monotonic_deadline(Duration::from_secs(30))?;
        let mut bootstrap = Bootstrap::prepare(owner, role, digest, deadline)?;
        let mut child = bootstrap.spawn(&mut command)?;
        drop(command);
        if let Err(error) = bootstrap.await_ready().and_then(|()| bootstrap.release()) {
            let _ = child.kill();
            let _ = child.wait();
            return Err(error.context(format!("Owned {role:?} not admitted")));
        }
        Ok(child)
    }

    /// Wait for `ready`, failing if a child exits first.
    fn wait_for(what: &str, children: &mut [Child], ready: impl Fn() -> bool) -> Result<()> {
        let deadline = Instant::now() + STEP_TIMEOUT;
        while !ready() {
            for child in children.iter_mut() {
                if let Some(status) = child.try_wait()? {
                    bail!("A child exited before {what}: {status}");
                }
            }
            ensure!(Instant::now() < deadline, "Timed out waiting for {what}");
            std::thread::sleep(Duration::from_millis(100));
        }
        Ok(())
    }

    fn log_file(logs: &Path, name: &str) -> Result<File> {
        Ok(OpenOptions::new()
            .create(true)
            .append(true)
            .mode(0o600)
            .open(logs.join(name))?)
    }

    /// Stop the children in order (adapter or engine first, application
    /// last), then remove the node's sockets so a later start can bind them.
    fn stop(children: &mut Vec<Child>, home: &Path) -> Result<()> {
        for child in children.iter_mut() {
            unsafe { libc::kill(child.id() as i32, libc::SIGTERM) };
            let deadline = Instant::now() + Duration::from_secs(15);
            while child.try_wait()?.is_none() {
                if Instant::now() >= deadline {
                    let _ = child.kill();
                    child.wait()?;
                    break;
                }
                std::thread::sleep(Duration::from_millis(100));
            }
        }
        children.clear();
        for socket in [
            home.join("abci").join("app.sock"),
            home.join("data").join("rpc.sock"),
            home.join("data").join("rpc-operator.sock"),
        ] {
            if socket.exists() {
                fs::remove_file(&socket)?;
            }
        }
        Ok(())
    }

    fn node(args: &[String]) -> Result<()> {
        let (mut bin, mut net, mut logs, mut index) = (None, None, None, None);
        let (mut archive, mut adapter, mut engine_args) = (false, None, Vec::new());
        for (flag, value) in flag_pairs(args)? {
            match flag.as_str() {
                "--bin" => bin = Some(PathBuf::from(value)),
                "--net" => net = Some(PathBuf::from(value)),
                "--logs" => logs = Some(PathBuf::from(value)),
                "--node" => index = Some(value.parse::<usize>().context("--node")?),
                "--archive" => archive = true,
                "--adapter-listen" => {
                    adapter = Some(value.parse::<SocketAddr>().context("--adapter-listen")?)
                }
                "--engine-arg" => engine_args.push(value),
                _ => bail!("unknown flag {flag}"),
            }
        }
        let (bin, net, logs) = (
            bin.context("--bin")?,
            net.context("--net")?,
            logs.context("--logs")?,
        );
        let index = index.context("--node")?;
        ensure!(
            bin.is_absolute() && net.is_absolute() && logs.is_absolute(),
            "Paths must be absolute"
        );
        if let Some(address) = adapter {
            ensure!(
                address.ip().is_loopback(),
                "The adapter listens on loopback only"
            );
        }
        check_confinement()?;
        let owner = OwnerThread::new()?;
        for signal in [libc::SIGTERM, libc::SIGINT] {
            ensure!(
                unsafe { libc::signal(signal, on_signal as libc::sighandler_t) } != libc::SIG_ERR,
                "Install the stop handler"
            );
        }
        let home = net.join(format!("node{index}"));
        let (_, context_hex) = context();
        let log = |role: &str| log_file(&logs, &format!("node{index}-{role}.log"));
        let (app_in_read, app_in_write) = pipe()?;
        let (app_out_read, app_out_write) = pipe()?;

        let mut app = Command::new(bin.join("consensus_stdio"));
        app.arg("--config")
            .arg(net.join("application-config.json"))
            .arg("--genesis")
            .arg(net.join("native-genesis.json"))
            .arg("--db")
            .arg(home.join("appdb"))
            .arg("--release-manifest-sha512")
            .arg(&context_hex);
        if archive {
            app.args(["--block-history", "archive"]);
        }
        app.env_clear()
            .stdin(Stdio::from(app_in_read))
            .stdout(Stdio::from(app_out_write))
            .stderr(log("app")?);
        // Stopped in vector order: engine (and adapter) before bridge and
        // application.
        let mut children = vec![spawn_owned(&owner, Role::Application, app, None)?];

        let socket = home.join("abci").join("app.sock");
        let (input, output) = (
            high(app_in_write.as_raw_fd())?,
            high(app_out_read.as_raw_fd())?,
        );
        drop((app_in_write, app_out_read));
        let mut bridge = Command::new(bin.join("dytallix-comet-bridge"));
        bridge
            .arg("--socket")
            .arg(format!("unix://{}", socket.display()))
            .args([
                "--application-channel=inherited-pipes-v1",
                "--application-input-fd=3",
                "--application-output-fd=4",
            ]);
        bridge
            .env_clear()
            .stdin(Stdio::null())
            .stdout(log("bridge")?)
            .stderr(log("bridge")?);
        let started = spawn_owned(
            &owner,
            Role::Bridge,
            bridge,
            Some((input.as_raw_fd(), output.as_raw_fd())),
        );
        drop((input, output));
        match started {
            Ok(child) => children.insert(0, child),
            Err(error) => {
                let _ = stop(&mut children, &home);
                return Err(error);
            }
        }
        let result = (|| -> Result<()> {
            wait_for("the bridge socket", &mut children, || socket.exists())?;
            let mut engine = Command::new(bin.join("dytallix-pqc-engine"));
            engine
                .args(["start", "--home"])
                .arg(&home)
                .args([
                    "--p2p-profile",
                    "dytallix-pqc-loopback-v1",
                    "--rpc-profile",
                    "dytallix-pqc-unix-v1",
                ])
                .args(&engine_args)
                .env_clear()
                .env("HOME", &home)
                .stdin(Stdio::null())
                .stdout(log("engine")?)
                .stderr(log("engine")?);
            children.insert(0, spawn_owned(&owner, Role::Engine, engine, None)?);
            let rpc = home.join("data").join("rpc.sock");
            wait_for("the engine RPC socket", &mut children, || rpc.exists())?;
            if let Some(address) = adapter {
                let mut command = Command::new(bin.join("dytallix-pqc-http-adapter"));
                command
                    .arg("--release-manifest-sha512")
                    .arg(&context_hex)
                    .args(["--profile", ADAPTER_PROFILE, "--home"])
                    .arg(&home)
                    .arg("--listen")
                    .arg(address.to_string())
                    .env_clear()
                    .stdin(Stdio::null())
                    .stdout(log("adapter")?)
                    .stderr(log("adapter")?);
                children.insert(0, spawn_owned(&owner, Role::Adapter, command, None)?);
                wait_for("the adapter listener", &mut children, || {
                    TcpStream::connect_timeout(&address, Duration::from_millis(200)).is_ok()
                })?;
            }
            Ok(())
        })();
        if let Err(error) = result {
            let _ = stop(&mut children, &home);
            return Err(error);
        }
        let ready = json!({"event": "ready", "node": index, "pids": children.iter().map(Child::id).collect::<Vec<_>>()});
        println!("{ready}");
        std::io::stdout().flush()?;
        // Run until told to stop; a child that stops on its own is a failure.
        let mut exited = None;
        while !STOP.load(Ordering::SeqCst) {
            owner.check()?;
            for child in children.iter_mut() {
                if let Some(status) = child.try_wait()? {
                    exited = Some(status);
                }
            }
            if exited.is_some() {
                break;
            }
            std::thread::sleep(Duration::from_millis(200));
        }
        stop(&mut children, &home)?;
        if let Some(status) = exited {
            bail!("A child of node {index} stopped on its own: {status}");
        }
        Ok(())
    }
}
