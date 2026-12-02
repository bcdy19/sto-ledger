package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bcdy19/sto-ledger/internal/ops"
	"github.com/ethereum/go-ethereum/common"
)

type requestView struct {
	ops.Request
	WalletLabel       string `json:"walletLabel,omitempty"`
	CounterpartyLabel string `json:"counterpartyLabel,omitempty"`
	SignerLabel       string `json:"signerLabel,omitempty"`
	// ErrorText is Error with known local addresses replaced by their names.
	ErrorText *string `json:"errorText,omitempty"`
}

func (s *Server) requestView(r ops.Request) requestView {
	v := requestView{Request: r}
	v.WalletLabel = s.label(r.Params.Wallet)
	v.CounterpartyLabel = s.label(r.Params.Counterparty)
	if r.Signer != nil {
		v.SignerLabel = s.label(*r.Signer)
	}
	if r.Error != nil {
		text := *r.Error
		for addr, name := range s.Labels {
			text = strings.ReplaceAll(text, addr.Hex(), name)
		}
		v.ErrorText = &text
	}
	return v
}

func (s *Server) label(address string) string {
	if !common.IsHexAddress(address) {
		return ""
	}
	return s.Labels[common.HexToAddress(address)]
}

// createRequest stores a request. The Idempotency-Key header makes retries safe: the same key
// and body return the stored request (200, Idempotent-Replayed: true); the same key with a
// different body is refused (409).
func (s *Server) createRequest(w http.ResponseWriter, r *http.Request) {
	var in ops.Input
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	req, replayed, err := s.Requests.Create(r.Context(), r.Header.Get("Idempotency-Key"), in)
	var invalid *ops.ValidationError
	switch {
	case errors.As(err, &invalid):
		writeError(w, http.StatusBadRequest, invalid.Msg)
		return
	case errors.Is(err, ops.ErrKeyReused):
		writeError(w, http.StatusConflict, err.Error())
		return
	case err != nil:
		s.fail(w, err)
		return
	}
	status := http.StatusCreated
	if replayed {
		w.Header().Set("Idempotent-Replayed", "true")
		status = http.StatusOK
	}
	w.Header().Set("Location", "/api/requests/"+strconv.FormatInt(req.ID, 10))
	writeJSONStatus(w, status, s.requestView(*req))
}

func (s *Server) listRequests(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 && v <= 200 {
		limit = v
	}
	rows, err := s.Requests.List(r.Context(), r.URL.Query().Get("status"), limit)
	if err != nil {
		s.fail(w, err)
		return
	}
	counts, err := s.Requests.Counts(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	views := make([]requestView, len(rows))
	for i, req := range rows {
		views[i] = s.requestView(req)
	}
	writeJSON(w, map[string]any{"requests": views, "counts": counts})
}

func (s *Server) getRequest(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "request id must be a positive number")
		return
	}
	req, err := s.Requests.Get(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	if req == nil {
		writeError(w, http.StatusNotFound, "no such request")
		return
	}
	writeJSON(w, s.requestView(*req))
}

type registryInvestorView struct {
	Wallet          string `json:"wallet"`
	Label           string `json:"label,omitempty"`
	InvestorID      string `json:"investorId"`
	Institution     string `json:"institution"`
	Verified        bool   `json:"verified"`
	RegisteredBlock uint64 `json:"registeredBlock"`
	Balance         string `json:"balance"`
}

func (s *Server) registry(w http.ResponseWriter, r *http.Request) {
	investors, agents, err := s.Store.Registry(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	views := make([]registryInvestorView, len(investors))
	for i, inv := range investors {
		views[i] = registryInvestorView{inv.Wallet.Hex(), s.Labels[inv.Wallet], inv.InvestorID, inv.Institution,
			inv.Verified, inv.RegisteredBlock, inv.Balance}
	}
	type agentView struct {
		Agent       string `json:"agent"`
		Label       string `json:"label,omitempty"`
		Institution string `json:"institution"`
	}
	agentViews := make([]agentView, len(agents))
	for i, a := range agents {
		agentViews[i] = agentView{a.Agent.Hex(), s.Labels[a.Agent], a.Institution}
	}
	// Known names on the local chain, so the console can offer them as recipients and pledgees.
	type known struct {
		Address string `json:"address"`
		Label   string `json:"label"`
	}
	knowns := []known{}
	for addr, label := range s.Labels {
		knowns = append(knowns, known{addr.Hex(), label})
	}
	writeJSON(w, map[string]any{"investors": views, "agents": agentViews, "known": knowns})
}

// CallbackSink is a stand-in receiver for result callbacks on the local network, so the console
// can show a delivery end to end. It checks the signature like a real receiver would.
type CallbackSink struct {
	Secret []byte
	mu     sync.Mutex
	recent []SinkEntry
}

type SinkEntry struct {
	ReceivedAt time.Time       `json:"receivedAt"`
	Valid      bool            `json:"signatureValid"`
	Body       json.RawMessage `json:"body"`
}

func (c *CallbackSink) receive(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		writeError(w, http.StatusBadRequest, "unreadable body")
		return
	}
	ts, _ := strconv.ParseInt(r.Header.Get("X-STO-Timestamp"), 10, 64)
	valid := r.Header.Get("X-STO-Signature") == ops.Sign(c.Secret, ts, body) && time.Since(time.Unix(ts, 0)).Abs() < 5*time.Minute
	c.mu.Lock()
	c.recent = append([]SinkEntry{{time.Now(), valid, body}}, c.recent...)
	if len(c.recent) > 20 {
		c.recent = c.recent[:20]
	}
	c.mu.Unlock()
	if !valid {
		writeError(w, http.StatusUnauthorized, "bad signature")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *CallbackSink) list(w http.ResponseWriter, r *http.Request) {
	c.mu.Lock()
	defer c.mu.Unlock()
	writeJSON(w, c.recent)
}
