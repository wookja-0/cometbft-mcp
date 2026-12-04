<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/logo/logo-dark.png">
    <img src="docs/logo/logo-light.png" width="480" alt="cometbft-mcp">
  </picture>
</p>

<p align="center">
  <a href="https://github.com/wookja-0/cometbft-mcp/actions/workflows/ci.yml"><img src="https://github.com/wookja-0/cometbft-mcp/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/wookja-0/cometbft-mcp/releases/latest"><img src="https://img.shields.io/github/v/release/wookja-0/cometbft-mcp?sort=semver" alt="Release"></a>
  <a href="https://registry.modelcontextprotocol.io/?q=io.github.wookja-0/cometbft-mcp"><img src="https://img.shields.io/badge/MCP_Registry-io.github.wookja--0%2Fcometbft--mcp-5b4bdb" alt="MCP Registry"></a>
  <a href="https://github.com/wookja-0/cometbft-mcp/pkgs/container/cometbft-mcp"><img src="https://img.shields.io/badge/ghcr.io-wookja--0%2Fcometbft--mcp-2496ED?logo=docker&logoColor=white" alt="Container"></a>
  <a href="https://glama.ai/mcp/servers/wookja-0/cometbft-mcp"><img src="https://glama.ai/mcp/servers/wookja-0/cometbft-mcp/badges/score.svg" alt="wookja-0/cometbft-mcp MCP server"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-blue" alt="License"></a>
</p>

<p align="center"><b>Ask your AI agent how your validators are doing — without giving it the keys.</b></p>

cometbft-mcp lets an AI agent check on [CometBFT](https://cometbft.com) nodes and validators. CometBFT is the consensus engine behind Cosmos Hub and most [Cosmos SDK](https://docs.cosmos.network) chains. A validator signs every block. A validator that misses too many blocks gets jailed: it stops earning, and it can be slashed.

This is a [Model Context Protocol](https://modelcontextprotocol.io/) (MCP) server. MCP is the standard that lets apps such as Claude, Cursor and VS Code use outside tools. The server reads your nodes and the chain, and judges what it reads the way an operator would. It cannot change anything.

<p align="center">
  <img src="docs/demo.gif" width="900" alt="Demo: a fleet check comes back ok; val3 goes down and validator_health reports 19 more misses until downtime jail; val2 goes down too and consensus_diagnosis reports no_quorum, naming val3 and val2">
  <br>
  <sub>Real tool output against the bundled localnet — nodes are actually stopped; waits are compressed. <a href="docs/demo/demo.sh">Reproduce it</a>.</sub>
</p>

## Before you install

- The server only reads. It sends `GET` requests to a fixed list of CometBFT and Cosmos SDK endpoints. It cannot sign, send transactions, unjail, restart or reconfigure anything, and it never reads key files.
- It needs the RPC of your nodes. Reach it through `localhost`, an SSH tunnel or a private network. Do not open RPC ports to the internet for this.
- What the server reads goes to your AI provider: node names, heights, validator addresses and peer counts. Peer IPs and node IDs are masked. Ask your organization before you use it on production nodes.
- It works with CometBFT 0.37 to 1.0 and ed25519 consensus keys. It does not work with gno.land (Tendermint2) yet.
- This is an early release (v0.x). The tool API can still change.

## Install

The buttons and the Claude Desktop extension start on the public endpoints of Cosmos Hub, so you can try the server before you [connect your nodes](#connect-your-nodes).

[![Add to Cursor](https://img.shields.io/badge/Add%20to-Cursor-000000?logo=cursor&logoColor=white)](https://cursor.com/en/install-mcp?name=cometbft&config=eyJjb21tYW5kIjoiZG9ja2VyIiwiYXJncyI6WyJydW4iLCItaSIsIi0tcm0iLCItZSIsIkNPTUVUQkZUX01DUF9DT05GSUdfWUFNTCIsImdoY3IuaW8vd29va2phLTAvY29tZXRiZnQtbWNwOmxhdGVzdCJdLCJlbnYiOnsiQ09NRVRCRlRfTUNQX0NPTkZJR19ZQU1MIjoie2Nvc21vczoge3Jlc3Q6IFwiaHR0cHM6Ly9jb3Ntb3MtcmVzdC5wdWJsaWNub2RlLmNvbVwifSwgbm9kZXM6IFt7bmFtZTogcHVibGljLCByb2xlOiBmdWxsLCBycGM6IFwiaHR0cHM6Ly9jb3Ntb3MtcnBjLnB1YmxpY25vZGUuY29tOjQ0M1wifV19In19) [![Install in VS Code](https://img.shields.io/badge/Install%20in-VS%20Code-0098FF?logo=visualstudiocode&logoColor=white)](https://insiders.vscode.dev/redirect/mcp/install?name=cometbft&config=%7B%22command%22%3A%22docker%22%2C%22args%22%3A%5B%22run%22%2C%22-i%22%2C%22--rm%22%2C%22-e%22%2C%22COMETBFT_MCP_CONFIG_YAML%22%2C%22ghcr.io%2Fwookja-0%2Fcometbft-mcp%3Alatest%22%5D%2C%22env%22%3A%7B%22COMETBFT_MCP_CONFIG_YAML%22%3A%22%7Bcosmos%3A%20%7Brest%3A%20%5C%22https%3A%2F%2Fcosmos-rest.publicnode.com%5C%22%7D%2C%20nodes%3A%20%5B%7Bname%3A%20public%2C%20role%3A%20full%2C%20rpc%3A%20%5C%22https%3A%2F%2Fcosmos-rpc.publicnode.com%3A443%5C%22%7D%5D%7D%22%7D%7D) [![Claude Desktop extension](https://img.shields.io/badge/Claude%20Desktop-.mcpb-D97757?logo=claude&logoColor=white)](https://github.com/wookja-0/cometbft-mcp/releases/latest)

For Claude Code, install the binary and run `init` in a terminal. It asks for your nodes, writes the config, and prints the `claude mcp add` command for you to run. The `-s user` flag in that command adds the server to all of your projects.

```bash
go install github.com/wookja-0/cometbft-mcp/cmd/cometbft-mcp@latest
cometbft-mcp init
```

To try it on Cosmos Hub without a config, run this instead of `init`:

```bash
claude mcp add cometbft -s user -e COMETBFT_MCP_CONFIG_YAML='{cosmos: {rest: "https://cosmos-rest.publicnode.com"}, nodes: [{name: public, role: full, rpc: "https://cosmos-rpc.publicnode.com:443"}]}' -- cometbft-mcp
```

For Claude Desktop on macOS, download `cometbft-mcp_<version>_darwin_arm64.mcpb` (Apple silicon) or `…_darwin_amd64.mcpb` (Intel) from the [latest release](https://github.com/wookja-0/cometbft-mcp/releases/latest) and open it. You do not need Go or Docker. The extension starts on Cosmos Hub. To switch it to your own nodes, see [Connect your nodes](#connect-your-nodes).

For Cursor and VS Code, the buttons add the server as a Docker container (`ghcr.io/wookja-0/cometbft-mcp:latest`) on Cosmos Hub. You need Docker running.

Other MCP clients use this configuration:

```json
{
  "mcpServers": {
    "cometbft": {
      "command": "cometbft-mcp",
      "args": ["--config", "/Users/you/.config/cometbft-mcp/config.yaml"]
    }
  }
}
```

Use absolute paths, because most clients do not expand `~`. Put it in the configuration file of your client:

- Claude Desktop without the extension: `~/Library/Application Support/Claude/claude_desktop_config.json` on macOS. Restart the app after you edit the file.
- Cursor: `~/.cursor/mcp.json` for all projects.
- VS Code: `.vscode/mcp.json`, with `"servers"` instead of `"mcpServers"` and `"type": "stdio"` in the server.
- Codex CLI: `~/.codex/config.toml`, as `[mcp_servers.cometbft]` with `command` and `args`.
- Gemini CLI: `~/.gemini/settings.json`.

### Other ways to install

- **Binary:** Linux and macOS (amd64/arm64) from [Releases](https://github.com/wookja-0/cometbft-mcp/releases). To check that a file was built by this repository's release workflow, run `gh attestation verify <file> --repo wookja-0/cometbft-mcp`.
- **Container:** `ghcr.io/wookja-0/cometbft-mcp:0.6.1`, distroless and non-root. Mount your config read-only at `/config/config.yaml`, or pass the YAML in `COMETBFT_MCP_CONFIG_YAML`.
- **MCP Registry:** [`io.github.wookja-0/cometbft-mcp`](https://registry.modelcontextprotocol.io/?q=io.github.wookja-0/cometbft-mcp)
- **Glama:** [glama.ai/mcp/servers/wookja-0/cometbft-mcp](https://glama.ai/mcp/servers/wookja-0/cometbft-mcp)

<details>
<summary><b>Docker for any client</b></summary>

```json
{
  "mcpServers": {
    "cometbft": {
      "command": "docker",
      "args": ["run", "-i", "--rm",
               "--mount", "type=bind,src=/Users/you/.config/cometbft-mcp/config.yaml,dst=/config/config.yaml,readonly",
               "ghcr.io/wookja-0/cometbft-mcp:0.6.1"]
    }
  }
}
```

Inside a container, `127.0.0.1` is the container itself. To reach SSH tunnels on the host, point the config at `host.docker.internal` (Docker Desktop), or add `--network host` (Linux).
</details>

[![cometbft-mcp MCP server – quality and maintenance score on Glama](https://glama.ai/mcp/servers/wookja-0/cometbft-mcp/badges/card.svg)](https://glama.ai/mcp/servers/wookja-0/cometbft-mcp)

## Try it

Ask your agent for something like this:

- "Is everything ok with my nodes?"
- "Is val-1 signing? How many more blocks can it miss before it gets jailed?"
- "The chain isn't producing blocks. Who isn't voting?"
- "Is there an upgrade coming? Are all my nodes on the same version?"
- "Is val-1 really behind its sentries, or does it have public peers?"
- "val-2 got a missed-blocks alert. What should I check?"

The server also has two prompts. Claude Code shows them as `/mcp__cometbft__daily_check` and `/mcp__cometbft__incident_triage`. `daily_check` sweeps everything and reports like an operator briefing. `incident_triage` takes a node and, optionally, a symptom. It gathers evidence first and ends with what to check on the host.

Real answers from the bundled local network:

```
val3 [critical]: signed 26/30 blocks (88–117), missed 4 (13.33%), 4 missed in a row at the head;
21 more misses until downtime jail (~37s at the current rate)
```

```
height 115 round 0 (Prevote) for 60s [critical]: prevotes 50.1%, precommits 0.0% of power —
no_quorum; not voting: val3, val2
```

The jail margin comes from the chain's own `x/slashing` counter, computed exactly as the SDK does. The halt diagnosis tells "not enough voting power online, and who is missing" apart from "validators online but not committing", such as an upgrade halt or an app hash error. Text marked `<untrusted>` came from the chain, so the agent treats it as data.

## Connect your nodes

`cometbft-mcp init` writes the config for you. It asks one question at a time, so run it in a terminal such as Terminal or iTerm, not in your MCP client.

1. Get the binary. With Go:
   ```bash
   go install github.com/wookja-0/cometbft-mcp/cmd/cometbft-mcp@latest
   ```
   Without Go, for example if you use only the Claude Desktop extension, download it. On an Intel Mac, use `amd64` instead of `arm64`, and on Linux, `linux` instead of `darwin`. Then run the commands below as `./cometbft-mcp`.
   ```bash
   curl -fsSL https://github.com/wookja-0/cometbft-mcp/releases/download/v0.6.1/cometbft-mcp_0.6.1_darwin_arm64.tar.gz | tar xz
   cd cometbft-mcp_0.6.1_darwin_arm64
   ```
2. Make the RPC of each node reachable from your computer, for example with an SSH tunnel. See [Reach your nodes](#reach-your-nodes).
3. Run `cometbft-mcp init` and type the RPC URL of each node. For each one, `init` reads `/status` and shows the chain, the height and whether the node is synced. A node with voting power becomes a validator, and its consensus address goes into the config. `init` warns you when a node is on another chain. Press Enter when you are done.
4. Optionally, add a validator that you cannot reach, by its consensus address, and a Cosmos SDK REST URL (port 1317, on a sentry or full node) for jail status, slashing margin and upgrades.
5. `init` shows the config. When you say yes, it writes the config to `~/.config/cometbft-mcp/config.yaml`. Only your user account can read that file.
6. Add the server to your client, then start a new session:
   - Claude Code: run the `claude mcp add` command that `init` prints.
   - Claude Desktop extension: open its settings and choose the file as **Config file**. Or clear the YAML setting: the extension then reads `~/.config/cometbft-mcp/config.yaml`.
   - Other clients: use the JSON that `init` prints.

```text
$ cometbft-mcp init
RPC URL (Enter when done): http://127.0.0.1:36657
  Chain cosmoshub-4, height 34168521, synced, validator with voting power 1203411.
  Role: validator, sentry or full [validator]:
  Consensus address 4F8E1D4E0B1C33F3B6F1E7B2B5E0C6A1D2E3F4A5 (from its status).
  Name [validator]: val-1
RPC URL (Enter when done): http://127.0.0.1:26657
  Chain cosmoshub-4, height 34168521, synced, no voting power.
  Role: validator, sentry or full [full]: sentry
  Name [sentry]: sentry-1
…
```

Like the server, `init` sends only `GET` requests and never asks for keys. To test the config later, run `cometbft-mcp check`. It prints a `node_status` report without an MCP client.

If a node shows an error code:

| Error code | Meaning | What to check |
|---|---|---|
| `rpc_unreachable` | Connection refused or DNS failure | URL and port, the SSH tunnel, firewall; the node process |
| `rpc_timeout` | No answer within `--timeout` | Node load, network latency; raise `--timeout` |
| `rpc_http_status` | Non-JSON HTTP error | A proxy or load balancer in front of the RPC; the URL path. `HTTP 429` is a public endpoint's rate limit: lower `--concurrency` |
| `rpc_bad_response` | Not a CometBFT JSON-RPC response | The URL points at something else (REST, gRPC-web, a web page) |
| `height_unavailable` | The node has pruned that height | Use a node with more history, or a smaller `window` |
| `rest_wrong_chain` | `cosmos.rest` is on another chain than the nodes | The REST URL |
| `no_slashing_module` / `no_gov_v1` (ok) | The chain does not have that module, e.g. an ICS consumer or an authority-run chain | Nothing: those checks do not apply there |
| `rest_not_found` / `no_signing_info` | The chain does not know the address | That `validator_address` is the **consensus** address, not `cosmos1…` / `cosmosvaloper1…` |
| `watched by validator_address only` | A node tool was called for a validator without `rpc` | Expected: only `validator_health` works for it |

### Reach your nodes

The server runs on your computer and reads your nodes over HTTP. It does not open SSH connections, because it never touches your SSH keys. So the RPC of your nodes must be reachable while you use it, and that includes the Claude Desktop extension. Choose one of these ways:

- **No SSH: watch your validator through a public RPC.** Signing, jail risk, halts and upgrades are judged from chain data, so a public RPC and the consensus address of your validator are enough. You do not see the sync status or the peers of your own nodes this way.
  ```yaml
  {cosmos: {rest: "https://cosmos-rest.publicnode.com"}, nodes: [{name: public, role: full, rpc: "https://cosmos-rpc.publicnode.com:443"}, {name: my-validator, role: validator, validator_address: "cosmosvalcons1..."}]}
  ```
- **An SSH tunnel that reconnects.** CometBFT binds RPC to `127.0.0.1` by default, so a tunnel needs no change on the node. Add one `Host` block per node to `~/.ssh/config`, each with its own local port:
  ```
  Host sentry-1
    HostName sentry-1.example.com
    LocalForward 26657 127.0.0.1:26657
    LocalForward 1317 127.0.0.1:1317
    ServerAliveInterval 30
    ExitOnForwardFailure yes
  ```
  Then keep it open with [autossh](https://www.harding.motd.ca/autossh/) (`brew install autossh` or `apt install autossh`). It starts ssh again when the connection drops or the node restarts:
  ```bash
  AUTOSSH_GATETIME=0 autossh -M 0 -f -N sentry-1
  ```
  Run it again after your computer restarts. `ssh -N sentry-1` in a terminal also works, until the connection drops.
- **A VPN** such as Tailscale, WireGuard or your company's VPN. Set `laddr` under `[rpc]` in the node's `config.toml` to its VPN address, allow the port only from the VPN, and put that address in the config.

Do not open RPC ports to the internet for this.

### Write the config yourself

The config has no place for keys, mnemonics or tokens. Fields that look like secrets are rejected. Start from the commented [`config.example.yaml`](config.example.yaml):

```yaml
# Optional: the Cosmos SDK layer (jail status, slashing margin, upgrades, monikers).
# Chain state is the same on every node: use a sentry's or full node's REST API.
cosmos:
  rest: http://127.0.0.1:1317

nodes:
  - name: sentry-1
    role: sentry                     # validator | sentry | full
    rpc: http://127.0.0.1:26657      # CometBFT RPC
  - name: val-1
    role: validator
    rpc: http://127.0.0.1:36657
    validator_address: cosmosvalcons1...   # keeps validator_health working while it is down
  - name: val-2
    role: validator                  # no rpc: watched by address only
    validator_address: cosmosvalcons1...
```

| Field | |
|---|---|
| `cosmos.rest` | Cosmos SDK REST (`app.toml` `[api]`, port 1317) of any synced node. Omit it for non-SDK chains. |
| `nodes[].name` | The name the agent uses for the node. |
| `nodes[].role` | `validator`, `sentry` or `full`. Commits are read from sentries and full nodes first, which keeps load off validators. |
| `nodes[].rpc` | CometBFT RPC (port 26657). Optional for a validator that has `validator_address`. |
| `nodes[].validator_address` | Validators only. The **consensus** address, hex or bech32 `…valcons1…` — not a wallet (`cosmos1…`) or operator (`cosmosvaloper1…`) address. Get it with `<appd> comet show-address`, from `/status` → `validator_info.address`, or from an explorer. |

### Other ways to give the config

The server takes the config from the first of these places that has one:

1. `--config <path>`. An empty value counts as unset.
2. `$COMETBFT_MCP_CONFIG_YAML`: the YAML itself, for places that take environment variables but not files, such as containers, hosted MCP runners and the Claude Desktop extension. Flow style fits any number of nodes on one line:
   ```yaml
   {cosmos: {rest: "http://127.0.0.1:1317"}, nodes: [{name: sentry-1, role: sentry, rpc: "http://127.0.0.1:26657"}, {name: val-1, role: validator, rpc: "http://127.0.0.1:36657", validator_address: "cosmosvalcons1..."}]}
   ```
3. `$COMETBFT_MCP_CONFIG`: a path.
4. `~/.config/cometbft-mcp/config.yaml`, which `init` writes.

Without a usable config, the server still starts. Its tools and prompts stay listed, and each call explains what to create. Fix the config, then restart the MCP server.

### Options

| Flag | Default | |
|---|---|---|
| `--config` | see above | Path to the config |
| `--concurrency` | `4` | Requests in flight across all nodes. Gentle on your own nodes. `8` suits most public RPCs; use less for rate-limited ones (HTTP 429). |
| `--timeout` | `10s` | Time limit for each request |
| `--reveal-network` | off | Show raw peer IPs, node IDs and transport errors to the model |

## Tools

All six tools are read-only. Every result has a `summary`, a `level` (`ok`, `warn`, `critical` or `unknown`) and `findings` with stable codes. `upgrade_readiness` appears only when `cosmos.rest` is set.

| Tool | What it does | Arguments |
| --- | --- | --- |
| `fleet_overview` | Checks every node and validator in one call: sync, peers, signing over the last 50 blocks, jail risk, the consensus round and the next upgrade. Start here for "is everything ok?". | |
| `node_status` | Shows whether each node is synced and following the chain: height, seconds since the last block, blocks behind the other nodes, and CometBFT and app versions. | `node` |
| `peer_health` | Counts peers, inbound and outbound, and peers on another chain. Flags a validator behind sentries that has public peers. Shows addresses only as a class. | `node` |
| `validator_health` | Shows whether a validator is signing: missed blocks, misses in a row and rank in the set. With `cosmos.rest`, it also shows jailed, tombstoned or bonded, and how many more blocks it can miss before it gets jailed, and how soon. | `node`, `window` (10–500, default 100) |
| `consensus_diagnosis` | When blocks stop, reads the current round and names the validators that are not voting, and whether more than 2/3 of voting power is voting. | `node` |
| `upgrade_readiness` | Shows the scheduled upgrade with an ETA, upgrade proposals in voting, and version differences across your nodes. It cannot see whether the new binary is ready on each host, and says so. | |

<details>
<summary><b>Finding codes</b></summary>

| Tool | Findings |
|---|---|
| `node_status` | `unreachable`, `catching_up`, `stale_head`, `behind_fleet`, `no_voting_power`, `address_mismatch` |
| `peer_health` | `no_peers`, `few_peers`, `no_outbound_peers`, `not_listening`, `validator_public_peers`, `peers_on_other_chain` |
| `validator_health` | `not_signing`, `missed_blocks`, `left_active_set`, `not_in_active_set`, `partial_data`, `no_data`; with `cosmos.rest`: `jail_risk`, `jail_imminent`, `time_to_jail`, `jailed`, `tombstoned`, `not_bonded`, `jail_after_grace`, `no_signing_info`, `no_slashing_module`, `staking_unavailable`, `cosmos_unavailable` |
| `consensus_diagnosis` | `no_quorum`, `stuck_with_quorum`, `many_rounds`, `vote_set_mismatch`. On a stalled height a new round starts every few seconds with no votes yet; then the previous round's votes are judged, and `votes_round` says which round they are from. |
| `upgrade_readiness` | `upgrade_soon`, `upgrade_height_reached`, `upgrade_halt`, `version_skew`, `plan_unavailable`, `proposals_unavailable`, `no_gov_v1` (no governance module, as on authority-run chains: only the plan is checked) |
</details>

## How it stays safe

The server is built so that it **cannot** do damage, rather than promising that it won't:

- **No keys.** No config field can point at `priv_validator_key.json`, a keyring or a mnemonic. The server reads no file besides the config.
- **Read-only.** One HTTP client sends only `GET` requests, to a fixed list of endpoints. `broadcast_*`, `unsafe_*`, `dial_*`, `check_tx` and `/cosmos/tx/` are denied outright. Redirects are never followed.
- **Masked network details.** Peer IPs appear only as a class, such as `private-ipv4`. Node IDs are truncated, and errors never carry an address. `--reveal-network` turns this off.
- **Untrusted node text.** Monikers, versions, error messages and upgrade plans are wrapped in `<untrusted>` tags, so a hostile peer or public RPC cannot give your agent instructions.
- **Gentle on nodes.** Requests in flight are capped, block scans are bounded, and commits are read from sentries and full nodes first.
- **Signed releases.** Release archives, extensions and images carry build-provenance attestations. CI actions and base images are pinned by digest.

[SECURITY.md](SECURITY.md) has the threat model and how to report a vulnerability. [How it decides](docs/how-it-decides.md) explains how it counts misses, computes the jail margin and finds who stopped voting.

## Compatibility

Smoke-tested on 2026-12-04 against 10 mainnets through public endpoints, read-only (`test/mainnet/`). On 2026-11-06, each result was also cross-checked against the chain's own state: the `x/slashing` miss counter and threshold, jailed, tombstoned and bonded status, the consensus address and the rank in the active set.

| Chain | CometBFT | Cosmos SDK | Notes |
|---|---|---|---|
| Cosmos Hub | 0.38.26 | 0.53.9-rc1 | 180 active / 640+ staking validators |
| Osmosis | 0.38.17 | 0.50.14 | |
| Celestia | 0.38.17 | 0.52.12 | |
| dYdX | 0.38.5 | 0.50.6 | ~1 s blocks |
| Injective | 1.0.1 | 0.50.15 | |
| Neutron | 0.38.19 | 0.53.4 | |
| Akash | 0.38.26 | 0.53.8 | |
| Juno | 0.38.22 | 0.53.7 | |
| Kava | 0.37.16 | 0.47.15 | |
| Noble | 0.38.19 | 0.50.14 | No `x/gov` (authority-run): the upgrade plan is checked, proposals are not |
| Stride | 0.39.0 | 0.54.3 | Tested 2026-11-06. ICS consumer, no `x/slashing`: judged on signing alone. Out of the smoke test since its public RPCs went offline (2026-11-27) |
| localnet (simd) | 0.39.4 | 0.54.4 | e2e: downtime, jail + unjail, upgrade, halt |

Versions are what the public endpoints' `/status` and `node_info` reported, without vendor suffixes; nodes behind one endpoint can differ. ed25519 consensus keys only. Not supported: Tendermint2 (gno.land).

## Questions

- **Can it unjail my validator, restart a node or send a transaction?** No. There is no code path that signs or writes. See [How it stays safe](#how-it-stays-safe).
- **Do I have to keep an SSH tunnel open?** Only to see your own nodes. To watch whether your validator signs and how close it is to jail, a public RPC is enough. See [Reach your nodes](#reach-your-nodes).
- **Does it need the RPC of my validator?** No. A validator can be watched by its consensus address alone. Its signatures are read from your sentries, full nodes or a public RPC.
- **Where do I run `cometbft-mcp init`?** In a terminal, not in your MCP client. See [Connect your nodes](#connect-your-nodes).
- **I run a validator and two sentries. How do I add them?** Run `cometbft-mcp init` and give it all three RPC URLs. See [Connect your nodes](#connect-your-nodes).
- **Does it support gno.land?** Not yet. Tendermint2's RPC differs from CometBFT's, and an adapter is planned. For gno.land itself, see [gnoverse/gno-mcp](https://github.com/gnoverse/gno-mcp).
- **What else is planned?** Jail status for ICS consumer chains, read from the provider chain, and secp256k1 consensus keys.
- **Why does a result say `unknown`?** The server could not read enough to judge, and it never guesses. Public endpoints such as cosmos.directory and Polkachu limit requests, and blocks they refuse count as unreadable. Lower `--concurrency`, or use your own node.
- **How fast is it?** `validator_health` over 100 blocks takes about 5 seconds on a public RPC at `--concurrency 8`, and about 10 seconds at the default of 4.
- **Why no disk or memory checks?** On purpose. node_exporter and your existing alerting cover host metrics. cometbft-mcp focuses on judgments that need chain rules.
- **Which clients does it support?** Any MCP client that starts servers as a local command.

## Contributing

Bug reports, chain compatibility reports and pull requests are welcome. [CONTRIBUTING.md](CONTRIBUTING.md) explains how to build the server, run the local network and test a change. [AGENTS.md](AGENTS.md) has the code map and the rules that must never break.

## License

[Apache-2.0](LICENSE)
