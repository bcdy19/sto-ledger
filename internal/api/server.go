// Package api serves the off-chain ledger to the operations console.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/bcdy19/sto-ledger/internal/chain"
	"github.com/bcdy19/sto-ledger/internal/ledger"
	"github.com/bcdy19/sto-ledger/internal/ops"
	"github.com/ethereum/go-ethereum/common"
)

// Token describes the security the ledger tracks.
type Token struct {
	ChainID      uint64         `json:"chainId"`
	Network      string         `json:"network"`
	Address      common.Address `json:"address"`
	Registry     common.Address `json:"registry"`
	Name         string         `json:"name"`
	Symbol       string         `json:"symbol"`
	SecurityCode string         `json:"securityCode"`
	// Finality is "latest" (QBFT) or "finalized": which blocks the book follows.
	Finality string `json:"finality"`
	// Explorer is a block explorer base URL for links, empty on the local chain.
	Explorer string `json:"explorer,omitempty"`
}

type HeadReader interface {
	BlockNumber(ctx context.Context) (uint64, error)
}

// Reconciler runs one reconciliation and stores its result.
type Reconciler interface {
	Run(ctx context.Context, trigger string) (*ledger.ReconRun, error)
}

type Server struct {
	Store    *ledger.Store
	Requests *ops.Requests
	// Sink, when set, accepts callbacks at /api/dev/callbacks (local network only).
	Sink       *CallbackSink
	Chain      HeadReader
	Reconciler Reconciler
	Token      Token
	Labels     map[common.Address]string
	// WebDir holds the built console (web/dist). Empty or missing means API only.
	WebDir string
	Log    *slog.Logger
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/overview", s.overview)
	mux.HandleFunc("GET /api/holdings", s.holdings)
	mux.HandleFunc("GET /api/wallets/{address}", s.wallet)
	mux.HandleFunc("GET /api/events", s.events)
	mux.HandleFunc("GET /api/reconciliations", s.listRuns)
	mux.HandleFunc("GET /api/reconciliations/{id}", s.getRun)
	mux.HandleFunc("POST /api/reconciliations", s.startRun)
	mux.HandleFunc("GET /api/ledger/actions", s.actions)
	mux.HandleFunc("POST /api/ledger/rebuild", s.rebuild)
	mux.HandleFunc("GET /api/registry", s.registry)
	if s.Requests != nil {
		mux.HandleFunc("POST /api/requests", s.createRequest)
		mux.HandleFunc("GET /api/requests", s.listRequests)
		mux.HandleFunc("GET /api/requests/{id}", s.getRequest)
	}
	if s.Sink != nil {
		mux.HandleFunc("POST /api/dev/callbacks", s.Sink.receive)
		mux.HandleFunc("GET /api/dev/callbacks", s.Sink.list)
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "unknown endpoint")
	})
	if s.WebDir != "" {
		if info, err := os.Stat(s.WebDir); err == nil && info.IsDir() {
			mux.Handle("/", spa(os.DirFS(s.WebDir)))
		}
	}
	return mux
}

type syncStatus struct {
	IndexedBlock *uint64    `json:"indexedBlock"`
	IndexedAt    *time.Time `json:"indexedAt"`
	HeadBlock    *uint64    `json:"headBlock"`
	// Lag is head minus indexed; nil while either is unknown.
	Lag *uint64 `json:"lag"`
}

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	summary, err := s.Store.Summary(ctx)
	if err != nil {
		s.fail(w, err)
		return
	}
	var status syncStatus
	cursor, err := s.Store.Cursor(ctx, s.Token.ChainID, s.Token.Address)
	if err != nil {
		s.fail(w, err)
		return
	}
	if cursor != nil {
		status.IndexedBlock, status.IndexedAt = &cursor.Block, &cursor.UpdatedAt
	}
	// The console still works from the database when the node is down; only the head is missing then.
	headCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if head, err := s.Chain.BlockNumber(headCtx); err == nil {
		status.HeadBlock = &head
		if cursor != nil && head >= cursor.Block {
			lag := head - cursor.Block
			status.Lag = &lag
		}
	}
	latest, err := s.Store.Runs(ctx, 1)
	if err != nil {
		s.fail(w, err)
		return
	}
	var reconciliation *ledger.ReconRun
	if len(latest) == 1 {
		reconciliation = &latest[0]
	}
	var requestCounts map[string]int
	if s.Requests != nil {
		if requestCounts, err = s.Requests.Counts(ctx); err != nil {
			s.fail(w, err)
			return
		}
	}
	writeJSON(w, map[string]any{"token": s.Token, "sync": status, "summary": summary, "reconciliation": reconciliation,
		"requests": requestCounts})
}

type holdingView struct {
	ledger.Holding
	Label string `json:"label,omitempty"`
}

func (s *Server) holdings(w http.ResponseWriter, r *http.Request) {
	rows, err := s.Store.Holdings(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	out := make([]holdingView, len(rows))
	for i, h := range rows {
		out[i] = holdingView{h, s.Labels[h.Wallet]}
	}
	writeJSON(w, out)
}

type pledgeView struct {
	ledger.Pledge
	PledgeeLabel string `json:"pledgeeLabel,omitempty"`
}

func (s *Server) wallet(w http.ResponseWriter, r *http.Request) {
	raw := r.PathValue("address")
	if !common.IsHexAddress(raw) {
		writeError(w, http.StatusBadRequest, "not an address")
		return
	}
	ctx := r.Context()
	wallet := common.HexToAddress(raw)
	holding, err := s.Store.Holding(ctx, wallet)
	if err != nil {
		s.fail(w, err)
		return
	}
	if holding == nil {
		writeError(w, http.StatusNotFound, "the ledger has no record of this wallet")
		return
	}
	pledges, err := s.Store.Pledges(ctx, wallet)
	if err != nil {
		s.fail(w, err)
		return
	}
	restrictions, err := s.Store.Restrictions(ctx, wallet)
	if err != nil {
		s.fail(w, err)
		return
	}
	events, err := s.Store.Events(ctx, &wallet, 100)
	if err != nil {
		s.fail(w, err)
		return
	}
	pledgeViews := make([]pledgeView, len(pledges))
	for i, p := range pledges {
		pledgeViews[i] = pledgeView{p, s.Labels[p.Pledgee]}
	}
	writeJSON(w, map[string]any{
		"holding":      holdingView{*holding, s.Labels[wallet]},
		"pledges":      pledgeViews,
		"restrictions": restrictions,
		"events":       s.eventViews(events),
	})
}

type eventView struct {
	ledger.EventRow
	InstructionLabel  string `json:"instructionLabel,omitempty"`
	WalletLabel       string `json:"walletLabel,omitempty"`
	CounterpartyLabel string `json:"counterpartyLabel,omitempty"`
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	limit := 30
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 && v <= 200 {
		limit = v
	}
	rows, err := s.Store.Events(r.Context(), nil, limit)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, s.eventViews(rows))
}

func (s *Server) eventViews(rows []ledger.EventRow) []eventView {
	out := make([]eventView, len(rows))
	for i, e := range rows {
		v := eventView{EventRow: e}
		if e.InstructionID != nil {
			v.InstructionLabel = chain.Text32(common.HexToHash(*e.InstructionID))
		}
		if e.Wallet != nil {
			v.WalletLabel = s.Labels[common.HexToAddress(*e.Wallet)]
		}
		if e.Counterparty != nil {
			v.CounterpartyLabel = s.Labels[common.HexToAddress(*e.Counterparty)]
		}
		out[i] = v
	}
	return out
}

type reconItemView struct {
	ledger.ReconItem
	SubjectLabel string `json:"subjectLabel,omitempty"`
	// For pledge items the field names the pledgee.
	PledgeeLabel string `json:"pledgeeLabel,omitempty"`
}

type reconRunView struct {
	ledger.ReconRun
	Items []reconItemView `json:"items"`
}

func (s *Server) runView(run *ledger.ReconRun) reconRunView {
	items := make([]reconItemView, len(run.Items))
	for i, it := range run.Items {
		v := reconItemView{ReconItem: it}
		if common.IsHexAddress(it.Subject) {
			v.SubjectLabel = s.Labels[common.HexToAddress(it.Subject)]
		}
		if pledgee, ok := strings.CutPrefix(it.Field, "pledgee "); ok && common.IsHexAddress(pledgee) {
			v.PledgeeLabel = s.Labels[common.HexToAddress(pledgee)]
		}
		items[i] = v
	}
	return reconRunView{ReconRun: *run, Items: items}
}

func (s *Server) listRuns(w http.ResponseWriter, r *http.Request) {
	runs, err := s.Store.Runs(r.Context(), 30)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, runs)
}

// getRun accepts a run id or "latest".
func (s *Server) getRun(w http.ResponseWriter, r *http.Request) {
	var id int64
	if raw := r.PathValue("id"); raw != "latest" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			writeError(w, http.StatusBadRequest, "run id must be a positive number or latest")
			return
		}
		id = parsed
	}
	run, err := s.Store.Run(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	if run == nil {
		writeError(w, http.StatusNotFound, "no such reconciliation run")
		return
	}
	writeJSON(w, s.runView(run))
}

func (s *Server) startRun(w http.ResponseWriter, r *http.Request) {
	run, err := s.Reconciler.Run(r.Context(), "console")
	if run == nil {
		if err == nil {
			err = errors.New("no result")
		}
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	// A run that stopped on an RPC error is still stored and returned; its error field says why.
	writeJSON(w, s.runView(run))
}

func (s *Server) actions(w http.ResponseWriter, r *http.Request) {
	actions, err := s.Store.Actions(r.Context(), 20)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, actions)
}

// rebuild empties the ledger; the indexer replays it from the deployment block on its next tick.
func (s *Server) rebuild(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Reason string `json:"reason"`
		RunID  *int64 `json:"runId"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	body.Reason = strings.TrimSpace(body.Reason)
	if body.Reason == "" {
		writeError(w, http.StatusBadRequest, "a reason is required")
		return
	}
	id, err := s.Store.Rebuild(r.Context(), body.Reason, body.RunID)
	if err != nil {
		s.fail(w, err)
		return
	}
	if s.Log != nil {
		s.Log.Warn("ledger rebuild requested", "action", id, "reason", body.Reason)
	}
	writeJSONStatus(w, http.StatusAccepted, map[string]int64{"actionId": id})
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	if s.Log != nil && !errors.Is(err, context.Canceled) {
		s.Log.Error("request failed", "err", err)
	}
	writeError(w, http.StatusInternalServerError, "internal error")
}

func writeJSON(w http.ResponseWriter, v any) { writeJSONStatus(w, http.StatusOK, v) }

func writeJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// spa serves the built console and falls back to index.html so client-side routes survive a reload.
func spa(files fs.FS) http.Handler {
	fileServer := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(filepath.Clean(r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		if _, err := fs.Stat(files, name); err != nil {
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			fileServer.ServeHTTP(w, r2)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}
