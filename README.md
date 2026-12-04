<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/logo/logo-dark.png">
    <img src="docs/logo/logo-light.png" width="480" alt="cometbft-mcp">
  </picture>
</p>

<p align="center">
  <a href="https://github.com/wookja-0/cometbft-mcp/actions/workflows/ci.yml"><img src="https://github.com/wookja-0/cometbft-mcp/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/wookja-0/cometbft-mcp/actions/workflows/e2e.yml"><img src="https://github.com/wookja-0/cometbft-mcp/actions/workflows/e2e.yml/badge.svg" alt="e2e"></a>
  <a href="https://github.com/wookja-0/cometbft-mcp/releases/latest"><img src="https://img.shields.io/github/v/release/wookja-0/cometbft-mcp?sort=semver" alt="Release"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/wookja-0/cometbft-mcp" alt="Go"></a>
  <a href="https://registry.modelcontextprotocol.io/v0/servers?search=io.github.wookja-0/cometbft-mcp"><img src="https://img.shields.io/badge/MCP_Registry-io.github.wookja--0%2Fcometbft--mcp-5b4bdb" alt="MCP Registry"></a>
  <a href="https://glama.ai/mcp/servers/wookja-0/cometbft-mcp"><img src="https://glama.ai/mcp/servers/wookja-0/cometbft-mcp/badges/score.svg" alt="Glama"></a>
  <a href="https://github.com/wookja-0/cometbft-mcp/pkgs/container/cometbft-mcp"><img src="https://img.shields.io/badge/ghcr.io-wookja--0%2Fcometbft--mcp-2496ED?logo=docker&logoColor=white" alt="Container"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-blue" alt="License"></a>
</p>

<p align="center"><b>Ask your AI agent how your validators are doing — without giving it the keys.</b></p>

cometbft-mcp lets an AI agent check on [CometBFT](https://cometbft.com) nodes and validators. CometBFT is the consensus engine behind Cosmos Hub and most [Cosmos SDK](https://docs.cosmos.network) chains. A validator signs every block, and a validator that misses too many gets jailed: it stops earning and can be slashed.

This is a [Model Context Protocol](https://modelcontextprotocol.io/) (MCP) server. MCP is the standard that lets apps such as Claude, Cursor and VS Code use outside tools. cometbft-mcp reads your nodes and the chain, judges what it reads the way an operator would, and can't change anything.

<p align="center">
  <img src="docs/demo.gif" width="900" alt="Demo: a fleet check comes back ok; val3 goes down and validator_health reports 19 more misses until downtime jail; val2 goes down too and consensus_diagnosis reports no_quorum, naming val3 and val2">
  <br>
  <sub>Real tool output against the bundled localnet — nodes are actually stopped; waits are compressed. <a href="docs/demo/demo.sh">Reproduce it</a>.</sub>
</p>

**Contents:** [Before you install](#before-you-install) · [Install](#install) · [Try it](#try-it) · [Watch your own nodes](#watch-your-own-nodes) · [Tools](#tools) · [Security model](#security-model) · [How it decides](#how-it-decides) · [Compatibility](#compatibility) · [Troubleshooting](#troubleshooting) · [Questions](#questions)

## Before you install

- **It only reads.** It sends `GET` requests to a fixed list of CometBFT and Cosmos SDK endpoints. It cannot sign, broadcast, unjail, restart or reconfigure anything, and it never reads key files. See the [security model](#security-model).
- **It needs your nodes' RPC.** Reach it through `localhost`, an SSH tunnel or a private network. Do not open RPC ports to the internet for this.
- **What it reads goes to your AI provider.** Tool results pass through your MCP client to the model: node names, heights, validator addresses, peer counts. Peer IPs and node IDs are masked. For production nodes, check with your organization first.
- **Public RPCs limit requests.** When one refuses a request, the result says `unknown`. It never guesses.
- **Chains:** CometBFT 0.37 to 1.0 with ed25519 consensus keys. Not gno.land (Tendermint2) yet. See [Compatibility](#compatibility).
- **Early release (v0.x).** The tool API may still change.

## Install

The buttons and the Claude Desktop extension start with Cosmos Hub's public endpoints, so you can try it before you point it at your own nodes.

[![Add to Cursor](https://img.shields.io/badge/Add%20to-Cursor-000000?logo=cursor&logoColor=white)](https://cursor.com/en/install-mcp?name=cometbft&config=eyJjb21tYW5kIjoiZG9ja2VyIiwiYXJncyI6WyJydW4iLCItaSIsIi0tcm0iLCItZSIsIkNPTUVUQkZUX01DUF9DT05GSUdfWUFNTCIsImdoY3IuaW8vd29va2phLTAvY29tZXRiZnQtbWNwOmxhdGVzdCJdLCJlbnYiOnsiQ09NRVRCRlRfTUNQX0NPTkZJR19ZQU1MIjoie2Nvc21vczoge3Jlc3Q6IFwiaHR0cHM6Ly9jb3Ntb3MtcmVzdC5wdWJsaWNub2RlLmNvbVwifSwgbm9kZXM6IFt7bmFtZTogcHVibGljLCByb2xlOiBmdWxsLCBycGM6IFwiaHR0cHM6Ly9jb3Ntb3MtcnBjLnB1YmxpY25vZGUuY29tOjQ0M1wifV19In19) [![Install in VS Code](https://img.shields.io/badge/Install%20in-VS%20Code-0098FF?logo=visualstudiocode&logoColor=white)](https://insiders.vscode.dev/redirect/mcp/install?name=cometbft&config=%7B%22command%22%3A%22docker%22%2C%22args%22%3A%5B%22run%22%2C%22-i%22%2C%22--rm%22%2C%22-e%22%2C%22COMETBFT_MCP_CONFIG_YAML%22%2C%22ghcr.io%2Fwookja-0%2Fcometbft-mcp%3Alatest%22%5D%2C%22env%22%3A%7B%22COMETBFT_MCP_CONFIG_YAML%22%3A%22%7Bcosmos%3A%20%7Brest%3A%20%5C%22https%3A%2F%2Fcosmos-rest.publicnode.com%5C%22%7D%2C%20nodes%3A%20%5B%7Bname%3A%20public%2C%20role%3A%20full%2C%20rpc%3A%20%5C%22https%3A%2F%2Fcosmos-rpc.publicnode.com%3A443%5C%22%7D%5D%7D%22%7D%7D) [![Claude Desktop extension](https://img.shields.io/badge/Claude%20Desktop-.mcpb-D97757?logo=claude&logoColor=white)](https://github.com/wookja-0/cometbft-mcp/releases/latest)

- **Cursor and VS Code:** the buttons add the server as a Docker container (`ghcr.io/wookja-0/cometbft-mcp:latest`). You need Docker running.
- **Claude Desktop (macOS):** download `cometbft-mcp_<version>_darwin_arm64.mcpb` (Apple silicon) or `…_darwin_amd64.mcpb` (Intel) from the [latest release](https://github.com/wookja-0/cometbft-mcp/releases/latest) and open it. You do not need Go or Docker. In the extension's settings, the node list is one line of YAML, or a **Config file** written by [`cometbft-mcp init`](#watch-your-own-nodes).
- **Claude Code:**
  ```bash
  go install github.com/wookja-0/cometbft-mcp/cmd/cometbft-mcp@latest
  cometbft-mcp init    # asks for your nodes' RPC URLs and writes the config
  claude mcp add cometbft -s user -- cometbft-mcp --config "$HOME/.config/cometbft-mcp/config.yaml"
  ```
  To try it first without a config file, use the public Cosmos Hub config inline:
  ```bash
  claude mcp add cometbft -s user -e COMETBFT_MCP_CONFIG_YAML='{cosmos: {rest: "https://cosmos-rest.publicnode.com"}, nodes: [{name: public, role: full, rpc: "https://cosmos-rpc.publicnode.com:443"}]}' -- cometbft-mcp
  ```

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

Use absolute paths: most clients do not expand `~`. Put it in the configuration file of your client:

- Claude Desktop: `~/Library/Application Support/Claude/claude_desktop_config.json` on macOS. Restart the app after you edit it.
- Cursor: `~/.cursor/mcp.json` for all projects.
- VS Code: `.vscode/mcp.json`, with `"servers"` instead of `"mcpServers"` and `"type": "stdio"` in the server.
- Codex CLI: `~/.codex/config.toml`, as `[mcp_servers.cometbft]` with `command` and `args`.
- Gemini CLI: `~/.gemini/settings.json`.

| Other ways to get it | |
|---|---|
| **Binary** | Linux and macOS (amd64/arm64) from [Releases](https://github.com/wookja-0/cometbft-mcp/releases), with build-provenance attestations: `gh attestation verify <file> --repo wookja-0/cometbft-mcp` |
| **Container** | `ghcr.io/wookja-0/cometbft-mcp:0.5.0` — distroless, non-root. Mount your config read-only at `/config/config.yaml`, or pass the YAML in `COMETBFT_MCP_CONFIG_YAML`. |
| **MCP Registry** | [`io.github.wookja-0/cometbft-mcp`](https://registry.modelcontextprotocol.io/v0/servers?search=io.github.wookja-0/cometbft-mcp) |
| **Glama** | [glama.ai/mcp/servers/wookja-0/cometbft-mcp](https://glama.ai/mcp/servers/wookja-0/cometbft-mcp) |

<details>
<summary><b>Docker for any client</b></summary>

```json
{
  "mcpServers": {
    "cometbft": {
      "command": "docker",
      "args": ["run", "-i", "--rm",
               "--mount", "type=bind,src=/Users/you/.config/cometbft-mcp/config.yaml,dst=/config/config.yaml,readonly",
               "ghcr.io/wookja-0/cometbft-mcp:0.5.0"]
    }
  }
}
```

Inside a container `127.0.0.1` is the container itself: point the config at `host.docker.internal` (Docker Desktop) or add `--network host` (Linux) to reach SSH tunnels on the host.
</details>

[![cometbft-mcp MCP server – quality and maintenance score on Glama](https://glama.ai/mcp/servers/wookja-0/cometbft-mcp/badges/card.svg)](https://glama.ai/mcp/servers/wookja-0/cometbft-mcp)

## Try it

Ask your agent something like this:

- "Is everything ok with my nodes?" — or run the `daily_check` prompt.
- "Is val-1 signing? How many more blocks can it miss before it gets jailed?"
- "The chain isn't producing blocks. Who isn't voting?"
- "Is there an upgrade coming? Are all my nodes on the same version?"
- "Is val-1 really behind its sentries, or does it have public peers?"
- "val-2 got a missed-blocks alert. What should I check?" — or run the `incident_triage` prompt.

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

## Watch your own nodes

The config lists your nodes. It has no place for keys, mnemonics or tokens, and fields that look like secrets are rejected.

The quickest way to write it is `cometbft-mcp init`. You type each node's RPC URL. It reads the node's status, fills in the chain, the role and the validator's consensus address, and warns if a node is on another chain. It shows the config, asks before writing `~/.config/cometbft-mcp/config.yaml` (or the `--config` path) readable only by you, and prints the command to register the server with Claude Code, Claude Desktop or any other client. Like the server, it only sends GET requests and never asks for keys.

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

To write it by hand, start from the commented [`config.example.yaml`](config.example.yaml):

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

**Reaching nodes.** Only port 26657 is used, and 1317 on one node. CometBFT binds RPC to `127.0.0.1` by default, so an SSH tunnel needs no node changes and no open ports: `ssh -N -L 36657:127.0.0.1:26657 val-1`.

**Where the config comes from**, first match wins:

1. `--config <path>`
2. `$COMETBFT_MCP_CONFIG_YAML`: the YAML itself, for places that take environment variables but not files (containers, hosted MCP runners, the Claude Desktop extension). Flow style fits on one line, any number of nodes included:
   ```yaml
   {cosmos: {rest: "http://127.0.0.1:1317"}, nodes: [{name: sentry-1, role: sentry, rpc: "http://127.0.0.1:26657"}, {name: val-1, role: validator, rpc: "http://127.0.0.1:36657", validator_address: "cosmosvalcons1..."}]}
   ```
3. `$COMETBFT_MCP_CONFIG`: a path
4. `~/.config/cometbft-mcp/config.yaml`

An empty `--config` counts as unset. `cometbft-mcp check` prints a `node_status` report in the terminal, without an MCP client, so you can test a config. Without a usable config the server still starts: its tools and prompts stay listed, and each call explains what to create. Fix the config and restart the MCP server.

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
| `fleet_overview` | Checks every node and validator in one call: sync, peers, signing over the last 50 blocks, jail risk, the consensus round and the scheduled upgrade. Start here for "is everything ok?". | |
| `node_status` | Shows whether each node is synced: height, seconds since the last block, `catching_up`, blocks behind the rest of the fleet, CometBFT and app versions. | `node` |
| `peer_health` | Shows peer counts, inbound and outbound, peers on public addresses and peers on another chain. Flags a validator behind sentries that has public peers. Addresses are shown only as a class. | `node` |
| `validator_health` | Shows whether a validator is signing: signed, nil-vote, missed and not-in-set blocks, misses in a row, rank and share of the set. With `cosmos.rest`: jailed, tombstoned or bonded, the chain's miss counter, misses left until jail, and time to jail when it is missing blocks right now. | `node`, `window` (10–500, default 100) |
| `consensus_diagnosis` | Reads the live round: each validator's prevote and precommit, and whether more than 2/3 of voting power is voting. Names who is missing at the prevotes, or at the precommits when a validator went down after prevoting. | `node` |
| `upgrade_readiness` | Shows the `x/upgrade` plan with an ETA from the measured block time, upgrade proposals in voting, and version skew across nodes. It can't see whether the new binary is staged on each host, and says so. | |

Prompts: `daily_check` sweeps everything and reports like an operator briefing. `incident_triage` (arguments `node` and an optional `symptom`) gathers evidence first and ends with what to check on the host.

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

## Security model

Validator operators should not have to trust an LLM with their infrastructure, so this server is built so that it **cannot** do damage, rather than promising it won't:

- **No keys, ever.** No config field can point at `priv_validator_key.json`, a keyring or a mnemonic; secret-looking fields are rejected by name. Nothing reads the filesystem besides the config.
- **Read-only by construction.** One HTTP client issues only `GET`s to a hard-coded allowlist: CometBFT `/status`, `/net_info`, `/validators`, `/commit`, `/consensus_state`, `/abci_info`, `/health`, and Cosmos SDK slashing, staking, upgrade and gov queries. `broadcast_*`, `unsafe_*`, `dial_*`, `check_tx`, `/dump_consensus_state` (it lists peer addresses) and `/cosmos/tx/` are denied outright; path parameters are pattern-checked; redirects are never followed; responses are size-capped.
- **Network details are masked.** Peer IPs appear only as a class (`private-ipv4`, `public-ipv4`, …), node IDs are truncated, and errors never carry an address, so a sentry-protected validator's IP does not end up in an LLM provider's logs. `--reveal-network` turns this off, explicitly.
- **Node text is untrusted.** Everything a node or REST server controls — monikers, versions, error messages, upgrade plans — is wrapped in `<untrusted>` tags or must match its expected format, so a hostile peer or public RPC cannot inject instructions into your agent.
- **Gentle on nodes.** A global concurrency cap and bounded block scans; commits are read from sentries or full nodes first.
- **Supply chain.** Release archives and images carry build-provenance attestations; CI actions and base images are pinned by digest.

Threat model and reporting: [SECURITY.md](SECURITY.md).

## How it decides

**Liveness.** A CometBFT commit lists every validator in the set at that height, in voting-power order, but **absent signatures carry no address**. So the tool looks for the validator's address in each commit; when it is not there, it reads the validator set at that height and the signature at the validator's index: absent means *missed*, no index means *not in the set*. It scans canonical commits only, up to `latest − 1`: the commit a node returns for the newest height is its *seen commit*, holding only the precommits that arrived before +2/3, where a validator behind a sentry routinely looks absent. Canonical commits are also what downtime slashing counts.

**Jail risk.** With the Cosmos SDK layer it reads the chain's own inputs — `x/slashing` params and signing info, and `x/staking` matched by consensus key — and computes the threshold exactly as `x/slashing` does: `window − round_half_even(window × min_signed_per_window)`, including the grace period before `start_height + window`. A future `jailed_until` counts as jailed even if the staking lookup fails, because jailing resets the miss counter and would otherwise look like a clean record. `x/slashing` only counts the bonded set, so a validator outside it has no margin and no time to jail.

**Halts.** CometBFT needs more than 2/3 of voting power to prevote and precommit. `consensus_diagnosis` reads the current round's votes (CometBFT also lists the next round, still empty, which is skipped), checks each vote against the validator at its position, and sums the power that has voted. Online validators precommit (for the block or nil) once they see more than 2/3 prevotes, so when the prevotes have a quorum and the precommits never get one, the validators missing from the precommits are the ones that stopped — a node that went down mid-round.

## Compatibility

Tested on 2026-11-06 against 11 mainnets through public endpoints, read-only (`test/mainnet/`), and cross-checked against each chain's own state: the `x/slashing` miss counter and threshold, jailed / tombstoned / bonded status, consensus address and active-set rank.

| Chain | CometBFT | Cosmos SDK | Notes |
|---|---|---|---|
| Cosmos Hub | 0.38.25 | 0.53.8 | 180 active / 640+ staking validators |
| Osmosis | 0.38.22 | 0.50.14 | |
| Celestia | 0.38.17 | 0.52.12 | |
| dYdX | 0.38.5 | 0.50.6 | ~1 s blocks |
| Injective | 1.0.1 | 0.50.15 | |
| Neutron | 0.38.19 | 0.53.4 | |
| Akash | 0.38.19 | 0.53.7 | |
| Juno | 0.38.22 | 0.53.7 | |
| Kava | 0.37.16 | 0.47.15 | |
| Noble | 0.38.19 | 0.50.14 | No `x/gov` (authority-run): the upgrade plan is checked, proposals are not |
| Stride | 0.39.0 | 0.54.3 | ICS consumer, no `x/slashing`: judged on signing liveness alone. Its public RPC endpoints were all offline on 2026-11-27, so it is no longer in the recurring smoke test |
| localnet (simd) | 0.39.4 | 0.54.4 | e2e: downtime, jail + unjail, upgrade, halt |

Versions are what the chains' `/status` and `node_info` reported. ed25519 consensus keys only. Not supported: Tendermint2 (gno.land).

**Speed and rate limits.** `validator_health` (100 blocks) takes ~5 s over a public RPC at `--concurrency 8`, ~10 s at the default 4. Some public endpoints (cosmos.directory, Polkachu) limit requests by volume: blocks they refuse count as unreadable and the result is `unknown`, never a guess. Lower `--concurrency` or use your own node.

## Troubleshooting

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

## Questions

- **Can it unjail my validator, restart a node or send a transaction?** No. There is no code path that signs or writes. See the [security model](#security-model).
- **Does it need my validator's RPC?** No. A validator can be watched by `validator_address` alone. Its signatures are read from your sentries, full nodes or a public RPC.
- **Does it support gno.land?** Not yet: Tendermint2's RPC differs from CometBFT's. For gno.land itself see [gnoverse/gno-mcp](https://github.com/gnoverse/gno-mcp).
- **Why no disk or memory checks?** On purpose. node_exporter and your existing alerting cover host metrics. cometbft-mcp focuses on judgments that need chain rules.
- **Which clients does it support?** Any MCP client that starts servers as a local command.

## Development

```bash
make test           # unit tests, no network
make lint
make localnet-up    # 4 validators + 1 sentry (simd) in Docker; writes localnet/config.yaml
make e2e            # MCP over stdio: downtime, a real jail + unjail, an upgrade proposal, a chain halt (~5 min)
go test -tags mainnet -v ./test/mainnet/   # read-only smoke test on 10 mainnets' public endpoints (~2 min)
```

The localnet's genesis is tuned so failures show up in seconds (50-block slashing window, 50% min signed, 60 s jail, 30 s voting). Try it interactively:

```bash
make build
claude mcp add cometbft-local -- "$PWD/bin/cometbft-mcp" --config "$PWD/localnet/config.yaml"
make localnet-stop VAL=val3           # "is val3 signing? how long until it's jailed?"
make localnet-stop VAL="val2 val3"    # halt the chain; wait a minute: "why did blocks stop?"
make localnet-down
```

CI runs lint and unit tests on every push and pull request (skipped when only docs change); the e2e suite runs daily, on demand, and on pull requests labeled `e2e`. Contributing: [CONTRIBUTING.md](CONTRIBUTING.md). The code map and the invariants that must never break: [AGENTS.md](AGENTS.md).

## Roadmap

- ICS consumer chains: read jail status from the provider chain
- secp256k1 consensus keys
- Tendermint2 (gno.land) adapter

## License

[Apache-2.0](LICENSE)
