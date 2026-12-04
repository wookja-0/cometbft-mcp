// Package setup is the `cometbft-mcp init` wizard. It asks for node URLs,
// reads each node's /status to fill in the chain, role and consensus
// address, and writes a config file. Like the server, it sends only
// allowlisted GET requests and never asks for or reads keys.
package setup

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/wookja-0/cometbft-mcp/internal/address"
	"github.com/wookja-0/cometbft-mcp/internal/config"
	"github.com/wookja-0/cometbft-mcp/internal/safehttp"
	"github.com/wookja-0/cometbft-mcp/internal/source/comet"
	"github.com/wookja-0/cometbft-mcp/internal/source/cosmos"
)

// NodeInfo is what the wizard learns from a node's /status. Every string is
// format-checked, so it is safe to print to a terminal.
type NodeInfo struct {
	ChainID     string // "" when the node reported a malformed one
	Height      int64
	CatchingUp  bool
	Address     string // upper-case hex consensus address; "" when malformed
	VotingPower int64
}

// Prober reads nodes for the wizard.
type Prober interface {
	Node(ctx context.Context, rpc *url.URL) (*NodeInfo, error)
	// RESTChainID returns the chain ID a Cosmos SDK REST endpoint serves.
	RESTChainID(ctx context.Context, rest *url.URL) (string, error)
}

var (
	chainIDRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,64}$`)
	hexAddrRe = regexp.MustCompile(`^[0-9A-Fa-f]{40}$`)
)

// HTTPProber reads nodes through safehttp.
type HTTPProber struct{ HTTP *safehttp.Client }

func (p HTTPProber) Node(ctx context.Context, rpc *url.URL) (*NodeInfo, error) {
	st, err := comet.NewClient(p.HTTP, rpc).Status(ctx)
	if err != nil {
		return nil, err
	}
	info := &NodeInfo{
		Height:      int64(st.SyncInfo.LatestBlockHeight),
		CatchingUp:  st.SyncInfo.CatchingUp,
		VotingPower: int64(st.ValidatorInfo.VotingPower),
	}
	if chainIDRe.MatchString(st.NodeInfo.Network) {
		info.ChainID = st.NodeInfo.Network
	}
	if hexAddrRe.MatchString(st.ValidatorInfo.Address) {
		info.Address = strings.ToUpper(st.ValidatorInfo.Address)
	}
	return info, nil
}

func (p HTTPProber) RESTChainID(ctx context.Context, rest *url.URL) (string, error) {
	ni, err := cosmos.NewClient(p.HTTP, rest).NodeInfo(ctx)
	if err != nil {
		return "", err
	}
	if !chainIDRe.MatchString(ni.DefaultNodeInfo.Network) {
		return "", errors.New("malformed chain ID")
	}
	return ni.DefaultNodeInfo.Network, nil
}

// Wizard asks for the nodes and writes the config to Path.
type Wizard struct {
	In      io.Reader
	Out     io.Writer
	Probe   Prober
	Path    string        // where to write the config
	Exe     string        // this binary, for the commands printed at the end
	Timeout time.Duration // per probe; default 10s

	in      *bufio.Scanner
	eof     bool
	chainID string // from the first node that reported one
	cfg     config.Config
}

// Run asks for the nodes, writes the config and prints how to register the
// server. It returns an error only when nothing was written.
func (w *Wizard) Run(ctx context.Context) error {
	w.in = bufio.NewScanner(w.In)
	if w.Timeout <= 0 {
		w.Timeout = 10 * time.Second
	}

	w.printf("cometbft-mcp init: choose the nodes to watch.\n")
	w.printf("Each node is read through its RPC status (GET only); keys are never asked for or read.\n")
	w.printf("Config file: %s\n", w.Path)

	w.printf("\nAdd your nodes by CometBFT RPC URL: validators, sentries or full nodes (e.g. http://127.0.0.1:26657).\n")
	for {
		raw := w.ask("RPC URL (Enter when done)", "")
		if raw == "" {
			if len(w.cfg.Nodes) > 0 {
				break
			}
			if w.eof {
				return errors.New("no nodes added; nothing written")
			}
			w.printf("  At least one RPC URL is needed to read the chain (a sentry, full node or public RPC).\n")
			continue
		}
		w.addRPCNode(ctx, raw)
	}

	w.printf("\nA validator you cannot reach directly can be watched by its consensus address alone,\n")
	w.printf("from the commits the nodes above serve.\n")
	for {
		raw := w.ask("Consensus address, hex or …valcons1… (Enter to skip)", "")
		if raw == "" {
			break
		}
		w.addAddressNode(raw)
	}

	w.printf("\nA Cosmos SDK REST API URL adds jail status, slashing margin and upgrades.\n")
	for {
		raw := w.ask(fmt.Sprintf("REST URL, e.g. %s (Enter to skip)", w.restExample()), "")
		if raw == "" || w.setREST(ctx, raw) {
			break
		}
	}

	data, err := w.render()
	if err != nil {
		return err
	}
	w.printf("\n%s", data)
	if _, err := os.Stat(w.Path); err == nil {
		if !w.confirm(fmt.Sprintf("%s already exists. Replace it", w.Path), false) {
			return errors.New("kept the existing config; nothing written")
		}
	} else if !w.confirm("Write this config", true) {
		return errors.New("nothing written")
	}
	if err := writeFile(w.Path, data); err != nil {
		return err
	}
	w.printf("\nWrote %s (readable only by you).\n", w.Path)
	w.printNextSteps()
	return nil
}

func (w *Wizard) addRPCNode(ctx context.Context, raw string) {
	u, err := config.ParseURL(raw)
	if err != nil {
		w.printf("  Not a usable URL: %v.\n", err)
		return
	}
	pctx, cancel := context.WithTimeout(ctx, w.Timeout)
	info, err := w.Probe.Node(pctx, u)
	cancel()

	role := config.RoleFull
	var addr string
	switch {
	case err != nil:
		w.printf("  Could not read its status (%s).\n", describe(err))
		if !w.confirm("  Add it anyway", false) {
			return
		}
	default:
		w.printf("  %s\n", info.summary())
		if info.ChainID != "" && w.chainID != "" && info.ChainID != w.chainID {
			w.printf("  This node is on %s, but the nodes before it are on %s.\n", info.ChainID, w.chainID)
			if !w.confirm("  Add it anyway", false) {
				return
			}
		}
		if w.chainID == "" {
			w.chainID = info.ChainID
		}
		if info.VotingPower > 0 {
			role = config.RoleValidator
		}
		addr = info.Address
	}

	role = w.askRole(role)
	n := config.Node{Role: role, RPC: u.String()}
	if role == config.RoleValidator {
		if addr != "" {
			// Recorded so validator_health keeps working while this node is down.
			n.ValidatorAddress = addr
			w.printf("  Consensus address %s (from its status).\n", addr)
		} else if a := w.askAddress("  Consensus address, hex or …valcons1… (Enter to read it from the node later)"); a != "" {
			n.ValidatorAddress = a
		}
	}
	n.Name = w.askName(string(role))
	w.cfg.Nodes = append(w.cfg.Nodes, n)
	w.printf("  Added %s (%s).\n", n.Name, n.Role)
}

func (w *Wizard) addAddressNode(raw string) {
	if _, err := address.ParseConsensus(raw); err != nil {
		w.printf("  Not a consensus address: %v.\n", err)
		return
	}
	n := config.Node{Role: config.RoleValidator, ValidatorAddress: strings.TrimSpace(raw)}
	n.Name = w.askName(string(config.RoleValidator))
	w.cfg.Nodes = append(w.cfg.Nodes, n)
	w.printf("  Added %s (validator, by address).\n", n.Name)
}

// setREST reports whether the question is settled: a URL was accepted or
// the operator declined to use the one given.
func (w *Wizard) setREST(ctx context.Context, raw string) bool {
	u, err := config.ParseURL(raw)
	if err != nil {
		w.printf("  Not a usable URL: %v.\n", err)
		return false
	}
	pctx, cancel := context.WithTimeout(ctx, w.Timeout)
	chainID, err := w.Probe.RESTChainID(pctx, u)
	cancel()
	switch {
	case err != nil:
		w.printf("  Could not read its node info (%s).\n", describe(err))
		if !w.confirm("  Use it anyway", false) {
			return false
		}
	case w.chainID != "" && chainID != w.chainID:
		w.printf("  It serves %s, but the nodes are on %s.\n", chainID, w.chainID)
		if !w.confirm("  Use it anyway", false) {
			return false
		}
	default:
		w.printf("  Chain %s.\n", chainID)
	}
	w.cfg.Cosmos = &config.Cosmos{REST: u.String()}
	return true
}

func (w *Wizard) askRole(def config.Role) config.Role {
	for {
		r := config.Role(strings.ToLower(w.ask("  Role: validator, sentry or full", string(def))))
		switch r {
		case config.RoleValidator, config.RoleSentry, config.RoleFull:
			return r
		}
		w.printf("  Type validator, sentry or full.\n")
	}
}

func (w *Wizard) askAddress(prompt string) string {
	for {
		a := w.ask(prompt, "")
		if a == "" {
			return ""
		}
		if _, err := address.ParseConsensus(a); err == nil {
			return a
		}
		w.printf("  Not a consensus address.\n")
	}
}

func (w *Wizard) askName(base string) string {
	def := base
	for i := 2; w.taken(def); i++ {
		def = base + "-" + strconv.Itoa(i)
	}
	for {
		name := w.ask("  Name", def)
		switch {
		case !config.ValidName(name):
			w.printf("  Use lowercase letters, digits, '.', '_' or '-' (at most 63).\n")
		case w.taken(name):
			w.printf("  %s is already used.\n", name)
		default:
			return name
		}
	}
}

func (w *Wizard) taken(name string) bool {
	_, ok := w.cfg.Node(name)
	return ok
}

// restExample suggests the REST port on a node's host, a sentry or full
// node first: the validator's own API can stay off.
func (w *Wizard) restExample() string {
	host := "127.0.0.1"
	for _, n := range w.cfg.Nodes {
		if u, err := url.Parse(n.RPC); err == nil && n.RPC != "" && u.Port() == "26657" {
			host = u.Hostname()
			if n.Role != config.RoleValidator {
				break
			}
		}
	}
	return "http://" + host + ":1317"
}

func (w *Wizard) render() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("# Written by `cometbft-mcp init`. Format and options:\n")
	buf.WriteString("# https://github.com/wookja-0/cometbft-mcp/blob/main/config.example.yaml\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&w.cfg); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	// Whatever the answers, the file must load.
	if _, err := config.Parse(buf.Bytes()); err != nil {
		return nil, fmt.Errorf("the config would not load: %w", err)
	}
	return buf.Bytes(), nil
}

func (w *Wizard) printNextSteps() {
	exe, path := shellQuote(w.Exe), shellQuote(w.Path)
	w.printf("\nNext, add the server to your MCP client:\n\n")
	w.printf("  Claude Code\n    claude mcp add --scope user cometbft -- %s --config %s\n\n", exe, path)
	w.printf("  Claude Desktop extension\n    Settings → Extensions → CometBFT Validator Ops → Configure → Config file: %s\n\n", w.Path)
	w.printf("  Other clients (JSON)\n    %s\n\n", clientJSON(w.Exe, w.Path))
	w.printf("Check the nodes from a terminal at any time:\n    %s check --config %s\n", exe, path)
}

func (i *NodeInfo) summary() string {
	var b strings.Builder
	if i.ChainID != "" {
		b.WriteString("Chain " + i.ChainID)
	} else {
		b.WriteString("Chain ID malformed")
	}
	fmt.Fprintf(&b, ", height %d", i.Height)
	if i.CatchingUp {
		b.WriteString(", catching up")
	} else {
		b.WriteString(", synced")
	}
	if i.VotingPower > 0 {
		fmt.Fprintf(&b, ", validator with voting power %d", i.VotingPower)
	} else {
		b.WriteString(", no voting power")
	}
	return b.String() + "."
}

// describe names a probe failure without anything the node sent: RPC error
// text is node-controlled and could carry terminal escape sequences.
func describe(err error) string {
	var he *safehttp.Error
	var ce *comet.Error
	var re *cosmos.Error
	switch {
	case errors.As(err, &he):
		return he.Error()
	case errors.As(err, &ce):
		return ce.Code
	case errors.As(err, &re):
		return re.Code
	case errors.Is(err, context.DeadlineExceeded):
		return "timed out"
	}
	return "unexpected response"
}

// ask prints the prompt and returns the trimmed answer, or def for an empty
// answer or end of input.
func (w *Wizard) ask(prompt, def string) string {
	if def != "" {
		w.printf("%s [%s]: ", prompt, def)
	} else {
		w.printf("%s: ", prompt)
	}
	if w.eof || !w.in.Scan() {
		w.eof = true
		w.printf("\n")
		return def
	}
	if a := strings.TrimSpace(w.in.Text()); a != "" {
		return a
	}
	return def
}

func (w *Wizard) confirm(prompt string, def bool) bool {
	hint := "y/N"
	if def {
		hint = "Y/n"
	}
	for {
		switch strings.ToLower(w.ask(prompt+"? ("+hint+")", "")) {
		case "":
			return def
		case "y", "yes":
			return true
		case "n", "no":
			return false
		}
	}
}

func (w *Wizard) printf(format string, args ...any) { fmt.Fprintf(w.Out, format, args...) }

// writeFile writes the config with owner-only permissions, replacing any old
// file in one step so a failure never leaves half a config behind.
func writeFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".config-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

var shellSafe = regexp.MustCompile(`^[A-Za-z0-9_./:+-]+$`)

func shellQuote(s string) string {
	if shellSafe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func clientJSON(exe, path string) string {
	type server struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
	}
	b, _ := json.Marshal(map[string]map[string]server{"mcpServers": {"cometbft": {exe, []string{"--config", path}}}})
	return string(b)
}
