package setup

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wookja-0/cometbft-mcp/internal/address"
	"github.com/wookja-0/cometbft-mcp/internal/config"
	"github.com/wookja-0/cometbft-mcp/internal/safehttp"
	"github.com/wookja-0/cometbft-mcp/internal/source/comet"
)

const valHex = "4F8E1D4E0B1C33F3B6F1E7B2B5E0C6A1D2E3F4A5"

type fakeProber struct {
	nodes map[string]*NodeInfo // by host:port
	rest  map[string]string    // chain ID by host:port
}

func (f fakeProber) Node(_ context.Context, u *url.URL) (*NodeInfo, error) {
	if n, ok := f.nodes[u.Host]; ok {
		return n, nil
	}
	return nil, &safehttp.Error{Code: "connection_refused", Detail: "the node refused the connection"}
}

func (f fakeProber) RESTChainID(_ context.Context, u *url.URL) (string, error) {
	if c, ok := f.rest[u.Host]; ok {
		return c, nil
	}
	return "", &safehttp.Error{Code: "timeout", Detail: "request timed out"}
}

var fleet = fakeProber{
	nodes: map[string]*NodeInfo{
		"10.0.0.1:26657": {ChainID: "test-1", Height: 100, Address: valHex, VotingPower: 10},
		"10.0.0.2:26657": {ChainID: "test-1", Height: 100, Address: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"},
		"10.0.0.3:26657": {ChainID: "other-1", Height: 7},
	},
	rest: map[string]string{"10.0.0.2:1317": "test-1", "10.0.0.9:1317": "other-1"},
}

// run feeds the answers, one per line, and returns the output and the
// written config (nil when none was written).
func run(t *testing.T, answers ...string) (string, *config.Config, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sub", "config.yaml")
	return runAt(t, path, answers...)
}

func runAt(t *testing.T, path string, answers ...string) (string, *config.Config, error) {
	t.Helper()
	var out bytes.Buffer
	w := &Wizard{
		In:    strings.NewReader(strings.Join(answers, "\n") + "\n"),
		Out:   &out,
		Probe: fleet,
		Path:  path,
		Exe:   "/usr/local/bin/cometbft-mcp",
	}
	err := w.Run(context.Background())
	cfg, lerr := config.Load(path)
	if lerr != nil {
		cfg = nil
	}
	return out.String(), cfg, err
}

func TestValidatorAndSentry(t *testing.T) {
	out, cfg, err := run(t,
		"http://10.0.0.1:26657", "", "", // detected validator; accept role and name
		"http://10.0.0.2:26657", "sentry", "", // no voting power; call it a sentry
		"", // done with RPC nodes
		"", // no address-only validators
		"http://10.0.0.2:1317",
		"", // write
	)
	if err != nil {
		t.Fatalf("Run: %v\n%s", err, out)
	}
	if cfg == nil {
		t.Fatalf("no config written\n%s", out)
	}
	if len(cfg.Nodes) != 2 {
		t.Fatalf("nodes = %+v", cfg.Nodes)
	}
	v, s := cfg.Nodes[0], cfg.Nodes[1]
	if v.Name != "validator" || v.Role != config.RoleValidator || v.ValidatorHex != valHex || v.RPC != "http://10.0.0.1:26657" {
		t.Errorf("validator = %+v", v)
	}
	if s.Name != "sentry" || s.Role != config.RoleSentry || s.ValidatorAddress != "" {
		t.Errorf("sentry = %+v", s)
	}
	if cfg.Cosmos == nil || cfg.Cosmos.REST != "http://10.0.0.2:1317" {
		t.Errorf("cosmos = %+v", cfg.Cosmos)
	}
	for _, want := range []string{
		"Chain test-1, height 100, synced, validator with voting power 10.",
		"Consensus address " + valHex,
		"claude mcp add --scope user cometbft -- /usr/local/bin/cometbft-mcp --config ",
		`{"mcpServers":{"cometbft":{"command":"/usr/local/bin/cometbft-mcp","args":["--config",`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q\n%s", want, out)
		}
	}
}

func TestFileIsOwnerOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cfg", "config.yaml")
	if _, _, err := runAt(t, path, "http://10.0.0.2:26657", "", "", "", "", "", ""); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("file mode = %v, want 0600", fi.Mode().Perm())
	}
	di, _ := os.Stat(filepath.Dir(path))
	if di.Mode().Perm() != 0o700 {
		t.Errorf("dir mode = %v, want 0700", di.Mode().Perm())
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("leftover files: %v", entries)
	}
}

func TestDefaultNamesDoNotCollide(t *testing.T) {
	_, cfg, err := run(t,
		"http://10.0.0.2:26657", "", "",
		"http://10.0.0.2:26657", "", "",
		"", "", "", "",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Names(); len(got) != 2 || got[0] != "full" || got[1] != "full-2" {
		t.Errorf("names = %v", got)
	}
}

func TestUnreachableNodeNeedsConfirmation(t *testing.T) {
	out, cfg, err := run(t,
		"http://10.0.0.8:26657", "", // unreachable; decline
		"http://10.0.0.8:26657", "y", "validator", "", "", // add anyway, no address
		"http://10.0.0.2:26657", "", "",
		"", "", "", "",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Could not read its status (connection_refused: the node refused the connection).") {
		t.Errorf("output:\n%s", out)
	}
	if len(cfg.Nodes) != 2 || cfg.Nodes[0].Role != config.RoleValidator || cfg.Nodes[0].ValidatorAddress != "" {
		t.Errorf("nodes = %+v", cfg.Nodes)
	}
}

func TestOtherChainNeedsConfirmation(t *testing.T) {
	out, cfg, err := run(t,
		"http://10.0.0.2:26657", "", "",
		"http://10.0.0.3:26657", "", // other chain; decline
		"", "", "", "",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "This node is on other-1, but the nodes before it are on test-1.") {
		t.Errorf("output:\n%s", out)
	}
	if len(cfg.Nodes) != 1 {
		t.Errorf("nodes = %+v", cfg.Nodes)
	}
}

func TestRESTOnOtherChainIsRefusedByDefault(t *testing.T) {
	out, cfg, err := run(t,
		"http://10.0.0.2:26657", "", "", "", "",
		"http://10.0.0.9:1317", "", // other chain; decline
		"", // skip REST
		"",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "It serves other-1, but the nodes are on test-1.") || cfg.Cosmos != nil {
		t.Errorf("cosmos = %+v\n%s", cfg.Cosmos, out)
	}
}

func TestAddressOnlyValidator(t *testing.T) {
	_, cfg, err := run(t,
		"http://10.0.0.2:26657", "", "", "",
		"not-an-address",
		valcons(t), "",
		"", "", "",
	)
	if err != nil {
		t.Fatal(err)
	}
	n, ok := cfg.Node("validator")
	if !ok || n.HasRPC() || n.ValidatorHex == "" {
		t.Errorf("nodes = %+v", cfg.Nodes)
	}
}

func valcons(t *testing.T) string {
	t.Helper()
	a, err := address.EncodeBech32("cosmosvalcons", bytes.Repeat([]byte{7}, 20))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestInvalidAnswersAreAskedAgain(t *testing.T) {
	out, cfg, err := run(t,
		"ftp://10.0.0.2:26657",
		"http://10.0.0.2:26657", "observer", "full", "Bad Name", "edge",
		"", "", "", "",
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Not a usable URL: scheme must be http or https.", "Type validator, sentry or full.", "Use lowercase letters"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q\n%s", want, out)
		}
	}
	if got := cfg.Names(); len(got) != 1 || got[0] != "edge" {
		t.Errorf("names = %v", got)
	}
}

func TestNoNodesWritesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	var out bytes.Buffer
	w := &Wizard{In: strings.NewReader(""), Out: &out, Probe: fleet, Path: path, Exe: "x"}
	if err := w.Run(context.Background()); err == nil {
		t.Fatal("want an error")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("config written: %v", err)
	}
}

func TestExistingConfigIsKeptUnlessConfirmed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := runAt(t, path, "http://10.0.0.2:26657", "", "", "", "", "", ""); err == nil {
		t.Fatal("want an error when the replacement is declined")
	}
	if b, _ := os.ReadFile(path); string(b) != "old" {
		t.Errorf("config replaced: %q", b)
	}
	if _, cfg, err := runAt(t, path, "http://10.0.0.2:26657", "", "", "", "", "", "y"); err != nil || cfg == nil {
		t.Fatalf("replace: %v", err)
	}
}

func TestDescribeHidesNodeText(t *testing.T) {
	err := &comet.Error{Code: comet.CodeRPCError, Detail: "\x1b]0;pwned\x07"}
	if got := describe(err); got != "rpc_error" {
		t.Errorf("describe = %q", got)
	}
}

func TestShellQuote(t *testing.T) {
	if got := shellQuote("/Users/a b/it's.yaml"); got != `'/Users/a b/it'\''s.yaml'` {
		t.Errorf("got %s", got)
	}
	if got := shellQuote("/usr/local/bin/cometbft-mcp"); got != "/usr/local/bin/cometbft-mcp" {
		t.Errorf("got %s", got)
	}
}

func TestRESTExamplePrefersSentry(t *testing.T) {
	out, _, _ := run(t, "http://10.0.0.1:26657", "", "", "http://10.0.0.2:26657", "sentry", "", "", "", "", "")
	if !strings.Contains(out, "REST URL, e.g. http://10.0.0.2:1317") {
		t.Errorf("output:\n%s", out)
	}
}

// A node controls every string in /status; only format-checked values may
// reach the terminal.
func TestHTTPProberDropsMalformedValues(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"jsonrpc":"2.0","id":-1,"result":{
			"node_info":{"network":"x\u001b]0;pwned\u0007","moniker":"\u001b[2J"},
			"sync_info":{"latest_block_height":"42","catching_up":true},
			"validator_info":{"address":"\u001b[31mZZ","voting_power":"5"}}}`)
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	info, err := HTTPProber{HTTP: safehttp.New(safehttp.Options{})}.Node(context.Background(), u)
	if err != nil {
		t.Fatal(err)
	}
	if info.ChainID != "" || info.Address != "" || info.Height != 42 || !info.CatchingUp || info.VotingPower != 5 {
		t.Errorf("info = %+v", info)
	}
	if s := info.summary(); strings.ContainsRune(s, 0x1b) {
		t.Errorf("summary carries an escape: %q", s)
	}
}

// Real localnet responses: a validator is told apart from a sentry by its
// voting power, and the REST endpoint reports the same chain.
func TestHTTPProberOnLocalnetFixtures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file := map[string]string{
			"/val0/status":   "../source/comet/testdata/status_val0.json",
			"/sentry/status": "../source/comet/testdata/status_sentry.json",
			"/rest/cosmos/base/tendermint/v1beta1/node_info": "../source/cosmos/testdata/node_info.json",
		}[r.URL.Path]
		b, err := os.ReadFile(file)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	}))
	defer srv.Close()
	p := HTTPProber{HTTP: safehttp.New(safehttp.Options{})}
	at := func(path string) *url.URL {
		u, _ := url.Parse(srv.URL + path)
		return u
	}

	val, err := p.Node(context.Background(), at("/val0"))
	if err != nil {
		t.Fatal(err)
	}
	if val.ChainID != "localnet-1" || val.VotingPower != 100 || val.Address != "89A28424AF509FE12A7EDF335CCE521F05C8C154" || val.Height != 21 || val.CatchingUp {
		t.Errorf("val0 = %+v", val)
	}
	sentry, err := p.Node(context.Background(), at("/sentry"))
	if err != nil || sentry.VotingPower != 0 {
		t.Errorf("sentry = %+v, %v", sentry, err)
	}
	chainID, err := p.RESTChainID(context.Background(), at("/rest"))
	if err != nil || chainID != "localnet-1" {
		t.Errorf("rest chain = %q, %v", chainID, err)
	}
}
