package ops_test

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bcdy19/sto-ledger/internal/ledger"
	"github.com/bcdy19/sto-ledger/internal/ops"
	"github.com/bcdy19/sto-ledger/internal/recon"
	"github.com/bcdy19/sto-ledger/internal/testenv"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/core/types"
)

type env struct {
	store     *ledger.Store
	w         *testenv.World
	requests  *ops.Requests
	processor *ops.Processor
	ctx       context.Context
}

func setup(t *testing.T) *env {
	t.Helper()
	store := testenv.OpenStore(t)
	w := testenv.NewWorld(t)
	p := &ops.Processor{
		DB: store.DB(), Chain: w.Sim.Client(), ChainID: big.NewInt(1337),
		Token: w.TokenAt, Registry: w.RegAt,
		Keys: ops.Keys{Operator: w.Operator, Agents: map[string]*ecdsa.PrivateKey{"INST-A": w.AgentA, "INST-B": w.AgentB}},
	}
	return &env{store: store, w: w, requests: &ops.Requests{DB: store.DB()}, processor: p, ctx: context.Background()}
}

func (e *env) create(t *testing.T, key string, in ops.Input) *ops.Request {
	t.Helper()
	req, _, err := e.requests.Create(e.ctx, key, in)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

// step runs the processor, mines a block, and runs it again to pick up receipts.
func (e *env) step(t *testing.T) {
	t.Helper()
	if err := e.processor.Step(e.ctx); err != nil {
		t.Fatal(err)
	}
	e.w.Sim.Commit()
	if err := e.processor.Step(e.ctx); err != nil {
		t.Fatal(err)
	}
}

// settle runs blocks until no request is open.
func (e *env) settle(t *testing.T) {
	t.Helper()
	for range 10 {
		e.step(t)
		open, err := e.requests.List(e.ctx, "open", 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(open) == 0 {
			return
		}
	}
	t.Fatal("requests are still open after 10 blocks")
}

func (e *env) get(t *testing.T, id int64) *ops.Request {
	t.Helper()
	req, err := e.requests.Get(e.ctx, id)
	if err != nil || req == nil {
		t.Fatalf("request %d: %v", id, err)
	}
	return req
}

func (e *env) balance(t *testing.T, name string) int64 {
	t.Helper()
	b, err := e.w.Token.BalanceOf(&bind.CallOpts{}, e.w.Addr(name))
	if err != nil {
		t.Fatal(err)
	}
	return b.Int64()
}

func u16(v uint16) *uint16 { return &v }

func TestRequestsRunToExecuted(t *testing.T) {
	e := setup(t)
	alice, bob, carol, bank := e.w.Addr("alice").Hex(), e.w.Addr("bob").Hex(), e.w.Addr("carol").Hex(), e.w.Addr("bank").Hex()
	issueA := e.create(t, "k-issue-a", ops.Input{Kind: ops.KindIssue, Wallet: alice, Amount: "100"})
	issueB := e.create(t, "k-issue-b", ops.Input{Kind: ops.KindIssue, Wallet: bob, Amount: "40"})
	pledge := e.create(t, "k-pledge", ops.Input{Kind: ops.KindPledge, Wallet: alice, Counterparty: bank, Amount: "30"})
	restrict := e.create(t, "k-restrict", ops.Input{Kind: ops.KindRestrict, Wallet: alice, Amount: "10", Reason: u16(7)})
	move := e.create(t, "k-move", ops.Input{Kind: ops.KindBookTransfer, Wallet: alice, Counterparty: carol, Amount: "50", Institution: "INST-A"})

	// First round: the two issues touch different wallets and go out together; alice's later requests wait.
	if err := e.processor.Step(e.ctx); err != nil {
		t.Fatal(err)
	}
	if a, b, p := e.get(t, issueA.ID), e.get(t, issueB.ID), e.get(t, pledge.ID); a.Status != "sent" || b.Status != "sent" || p.Status != "requested" {
		t.Fatalf("after one round: issueA %s, issueB %s, pledge %s", a.Status, b.Status, p.Status)
	}
	if n1, n2 := *e.get(t, issueA.ID).Nonce, *e.get(t, issueB.ID).Nonce; n2 != n1+1 {
		t.Errorf("operator nonces %d, %d are not consecutive", n1, n2)
	}
	e.settle(t)

	for _, r := range []*ops.Request{issueA, issueB, pledge, restrict, move} {
		got := e.get(t, r.ID)
		if got.Status != "executed" || got.TxHash == nil || got.BlockNumber == nil {
			t.Fatalf("request %d (%s): status %s, error %v", got.ID, got.Kind, got.Status, got.Error)
		}
		var statuses []string
		for _, entry := range got.Timeline {
			statuses = append(statuses, entry.Status)
		}
		if strings.Join(statuses, ",") != "requested,signed,sent,executed" {
			t.Errorf("request %d timeline = %v", got.ID, statuses)
		}
	}
	if *e.get(t, pledge.ID).BlockNumber <= *e.get(t, issueA.ID).BlockNumber {
		t.Error("the pledge was mined no later than the issue it depends on")
	}
	if got := *e.get(t, move.ID).Signer; got != e.w.Addr("agentA").Hex() {
		t.Errorf("book transfer signed by %s, want INST-A's agent", got)
	}
	if e.balance(t, "alice") != 50 || e.balance(t, "carol") != 50 {
		t.Errorf("balances alice %d, carol %d", e.balance(t, "alice"), e.balance(t, "carol"))
	}
	used, _ := e.w.Token.InstructionUsed(&bind.CallOpts{}, ops.InstructionID(*issueA.Instruction))
	if !used {
		t.Error("the request's instruction id is not marked used on chain")
	}
}

func TestIdempotencyKey(t *testing.T) {
	e := setup(t)
	alice := e.w.Addr("alice").Hex()
	first, replayed, err := e.requests.Create(e.ctx, "same-key", ops.Input{Kind: ops.KindIssue, Wallet: alice, Amount: "100"})
	if err != nil || replayed {
		t.Fatalf("first create: replayed=%v err=%v", replayed, err)
	}
	// Same request with the address in lower case and a leading zero: still the same body.
	again, replayed, err := e.requests.Create(e.ctx, "same-key", ops.Input{Kind: ops.KindIssue, Wallet: strings.ToLower(alice), Amount: "0100"})
	if err != nil || !replayed || again.ID != first.ID {
		t.Fatalf("retry: id %d vs %d, replayed=%v err=%v", again.ID, first.ID, replayed, err)
	}
	_, _, err = e.requests.Create(e.ctx, "same-key", ops.Input{Kind: ops.KindIssue, Wallet: alice, Amount: "101"})
	if !errors.Is(err, ops.ErrKeyReused) {
		t.Fatalf("different body with the same key: err = %v", err)
	}
	var invalid *ops.ValidationError
	if _, _, err := e.requests.Create(e.ctx, "k2", ops.Input{Kind: ops.KindIssue, Wallet: alice, Amount: "-1"}); !errors.As(err, &invalid) {
		t.Fatalf("negative amount: err = %v", err)
	}
	if _, _, err := e.requests.Create(e.ctx, "", ops.Input{Kind: ops.KindIssue, Wallet: alice, Amount: "1"}); !errors.As(err, &invalid) {
		t.Fatalf("missing key: err = %v", err)
	}
}

func TestPreflightRejectsWithoutUsingANonce(t *testing.T) {
	e := setup(t)
	alice, bob, carol := e.w.Addr("alice").Hex(), e.w.Addr("bob").Hex(), e.w.Addr("carol").Hex()
	e.create(t, "fund", ops.Input{Kind: ops.KindIssue, Wallet: alice, Amount: "10"})
	e.settle(t)

	cases := []struct {
		key  string
		in   ops.Input
		want string
	}{
		{"empty", ops.Input{Kind: ops.KindRedeem, Wallet: bob, Amount: "5"}, "InsufficientAvailable"},
		{"wrong-agent", ops.Input{Kind: ops.KindBookTransfer, Wallet: alice, Counterparty: carol, Amount: "1", Institution: "INST-B"}, "NotAgentFor"},
		{"no-key", ops.Input{Kind: ops.KindBookTransfer, Wallet: alice, Counterparty: carol, Amount: "1", Institution: "INST-Z"}, "no agent key"},
		{"twice", ops.Input{Kind: ops.KindRegisterInvestor, Wallet: alice, InvestorRef: "x", Institution: "INST-A"}, "AlreadyRegistered"},
	}
	for _, c := range cases {
		req := e.create(t, c.key, c.in)
		e.settle(t)
		got := e.get(t, req.ID)
		if got.Status != "rejected" || got.Error == nil || !strings.Contains(*got.Error, c.want) {
			t.Errorf("%s: status %s, error %v; want rejected with %s", c.key, got.Status, got.Error, c.want)
		}
		if got.Nonce != nil {
			t.Errorf("%s: a rejected request took nonce %d", c.key, *got.Nonce)
		}
	}
	// The next valid request continues from the node's nonce: no gap was left behind.
	ok := e.create(t, "after", ops.Input{Kind: ops.KindIssue, Wallet: alice, Amount: "1"})
	e.settle(t)
	if got := e.get(t, ok.ID); got.Status != "executed" {
		t.Fatalf("request after rejections: %s %v", got.Status, got.Error)
	}
}

// flakyChain fails the first broadcast, like a node that is briefly unreachable.
type flakyChain struct {
	ops.Chain
	failures atomic.Int32
}

func (c *flakyChain) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	if c.failures.Add(-1) >= 0 {
		return errors.New("connection refused")
	}
	return c.Chain.SendTransaction(ctx, tx)
}

func TestBroadcastFailureIsRetriedWithTheSameTransaction(t *testing.T) {
	e := setup(t)
	flaky := &flakyChain{Chain: e.processor.Chain}
	flaky.failures.Store(2) // the first send and the retry in the same round
	e.processor.Chain = flaky
	req := e.create(t, "k", ops.Input{Kind: ops.KindIssue, Wallet: e.w.Addr("alice").Hex(), Amount: "100"})

	if err := e.processor.Step(e.ctx); err != nil {
		t.Fatal(err)
	}
	signed := e.get(t, req.ID)
	if signed.Status != "signed" {
		t.Fatalf("after a failed broadcast the request is %s, want signed", signed.Status)
	}
	e.settle(t) // rebroadcast, mine, confirm
	got := e.get(t, req.ID)
	if got.Status != "executed" || *got.TxHash != *signed.TxHash {
		t.Fatalf("status %s, tx %v (signed as %v)", got.Status, got.TxHash, signed.TxHash)
	}
	if e.balance(t, "alice") != 100 {
		t.Fatalf("alice has %d, want exactly one issue of 100", e.balance(t, "alice"))
	}
}

// If the instruction already ran (an earlier attempt that the database never heard back from),
// the request is matched to that transaction instead of being sent again.
func TestAlreadyExecutedInstructionIsRecovered(t *testing.T) {
	e := setup(t)
	req := e.create(t, "k", ops.Input{Kind: ops.KindIssue, Wallet: e.w.Addr("alice").Hex(), Amount: "100"})
	id := ops.InstructionID(*req.Instruction)
	e.w.Send(e.w.Operator, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return e.w.Token.Issue(o, id, e.w.Addr("alice"), big.NewInt(100))
	})
	e.settle(t)
	got := e.get(t, req.ID)
	if got.Status != "executed" || got.TxHash == nil || got.Nonce != nil {
		t.Fatalf("recovered request: %+v", got)
	}
	if e.balance(t, "alice") != 100 {
		t.Fatalf("alice has %d, want 100", e.balance(t, "alice"))
	}
}

// Two redemptions that each fit on their own but not together: the second waits for the first
// and is then refused, so the wallet is never overdrawn.
func TestCompetingRequestsNeverOverdraw(t *testing.T) {
	e := setup(t)
	alice := e.w.Addr("alice").Hex()
	e.create(t, "fund", ops.Input{Kind: ops.KindIssue, Wallet: alice, Amount: "150"})
	e.settle(t)
	a := e.create(t, "a", ops.Input{Kind: ops.KindRedeem, Wallet: alice, Amount: "100"})
	b := e.create(t, "b", ops.Input{Kind: ops.KindRedeem, Wallet: alice, Amount: "100"})
	e.settle(t)
	ra, rb := e.get(t, a.ID), e.get(t, b.ID)
	executed := 0
	for _, r := range []*ops.Request{ra, rb} {
		switch r.Status {
		case "executed":
			executed++
		case "failed", "rejected":
			if r.Error == nil || !strings.Contains(*r.Error, "InsufficientAvailable") {
				t.Errorf("request %d %s without the reason: %v", r.ID, r.Status, r.Error)
			}
		default:
			t.Errorf("request %d still %s", r.ID, r.Status)
		}
	}
	if executed != 1 || e.balance(t, "alice") != 50 {
		t.Fatalf("executed %d, alice %d; want one redemption and 50 left", executed, e.balance(t, "alice"))
	}
}

func TestCallbackIsSignedAndRetried(t *testing.T) {
	e := setup(t)
	secret := []byte("test-secret")
	var calls atomic.Int32
	var verified atomic.Bool
	var body atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		ts, _ := strconv.ParseInt(r.Header.Get("X-STO-Timestamp"), 10, 64)
		verified.Store(r.Header.Get("X-STO-Signature") == ops.Sign(secret, ts, raw))
		body.Store(raw)
		if calls.Add(1) == 1 {
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	e.processor.Callbacks = &ops.Deliverer{DB: e.processor.DB, Secret: secret, Backoff: time.Millisecond}

	req := e.create(t, "k", ops.Input{Kind: ops.KindIssue, Wallet: e.w.Addr("alice").Hex(), Amount: "5", CallbackURL: server.URL})
	e.settle(t) // executed; first delivery fails
	time.Sleep(20 * time.Millisecond)
	if _, err := e.processor.Callbacks.Step(e.ctx); err != nil {
		t.Fatal(err)
	}
	got := e.get(t, req.ID)
	if len(got.Callbacks) != 1 || got.Callbacks[0].Status != "delivered" || got.Callbacks[0].Attempts != 2 {
		t.Fatalf("callbacks = %+v (calls %d)", got.Callbacks, calls.Load())
	}
	if !verified.Load() {
		t.Error("the receiver could not verify the signature")
	}
	var payload ops.CallbackPayload
	if err := json.Unmarshal(body.Load().([]byte), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Status != "executed" || payload.RequestID != req.ID || payload.TxHash == nil {
		t.Fatalf("payload = %+v", payload)
	}
}

// Reconciliation checks request records against the chain: a request marked rejected whose
// instruction did run is reported.
func TestReconciliationChecksRequests(t *testing.T) {
	e := setup(t)
	alice := e.w.Addr("alice").Hex()
	ok := e.create(t, "ok", ops.Input{Kind: ops.KindIssue, Wallet: alice, Amount: "10"})
	e.create(t, "refused", ops.Input{Kind: ops.KindRedeem, Wallet: e.w.Addr("bob").Hex(), Amount: "10"})
	e.settle(t)

	if _, err := e.w.Indexer(e.store).Sync(e.ctx); err != nil {
		t.Fatal(err)
	}
	r, err := recon.New(e.store, e.w.Sim.Client(), 1337, e.w.TokenAt, e.w.RegAt)
	if err != nil {
		t.Fatal(err)
	}
	run, err := r.Run(e.ctx, "test")
	if err != nil || run.Mismatches != 0 {
		t.Fatalf("clean run: %v %+v", err, run)
	}

	// Pretend the service lost track: the executed request is recorded as rejected.
	if _, err := e.store.DB().Exec(e.ctx, `UPDATE requests SET status = 'rejected' WHERE id = $1`, ok.ID); err != nil {
		t.Fatal(err)
	}
	run, err = r.Run(e.ctx, "test")
	if err != nil {
		t.Fatal(err)
	}
	if run.Mismatches != 1 || run.Items[0].Scope != "request" || run.Items[0].Subject != *ok.Instruction ||
		run.Items[0].LedgerValue != "false" || run.Items[0].ChainValue != "true" {
		t.Fatalf("items = %+v", run.Items)
	}
}

// Another sender (the demo script) takes the operator's next nonce between signing and sending.
// The request is signed again with a fresh nonce and still runs exactly once.
type nonceThief struct {
	ops.Chain
	steal func()
	done  atomic.Bool
}

func (c *nonceThief) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	if !c.done.Swap(true) {
		c.steal()
	}
	return c.Chain.SendTransaction(ctx, tx)
}

func TestNonceTakenByAnotherSenderIsResigned(t *testing.T) {
	e := setup(t)
	thief := &nonceThief{Chain: e.processor.Chain}
	thief.steal = func() {
		e.w.Send(e.w.Operator, func(o *bind.TransactOpts) (*types.Transaction, error) {
			return e.w.Token.Issue(o, e.w.ID(), e.w.Addr("bob"), big.NewInt(1))
		})
	}
	e.processor.Chain = thief
	req := e.create(t, "k", ops.Input{Kind: ops.KindIssue, Wallet: e.w.Addr("alice").Hex(), Amount: "100"})
	e.settle(t)
	got := e.get(t, req.ID)
	if got.Status != "executed" || e.balance(t, "alice") != 100 {
		t.Fatalf("status %s, alice %d", got.Status, e.balance(t, "alice"))
	}
	var resigned bool
	for _, entry := range got.Timeline {
		if entry.Status == "requested" && entry.Note != nil && strings.Contains(*entry.Note, "다시 서명") {
			resigned = true
		}
	}
	if !resigned {
		t.Fatalf("timeline has no re-sign entry: %+v", got.Timeline)
	}
}
