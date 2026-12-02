// Package ops takes registry requests from account institutions and carries each one through
// requested → signed → sent → executed (or failed / rejected), with idempotency keys,
// per-signer nonces, rebroadcasts and result callbacks.
package ops

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strings"
	"time"

	"github.com/bcdy19/sto-ledger/internal/chain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Kinds of request. Token operations carry an instruction id; registry operations do not.
const (
	KindIssue              = "issue"
	KindRedeem             = "redeem"
	KindBookTransfer       = "bookTransfer"
	KindPledge             = "pledge"
	KindReleasePledge      = "releasePledge"
	KindSeize              = "seize"
	KindReleaseSeizure     = "releaseSeizure"
	KindRestrict           = "restrict"
	KindReleaseRestriction = "releaseRestriction"
	KindRegisterInvestor   = "registerInvestor"
	KindSetVerified        = "setVerified"
)

type kindSpec struct {
	needsCounterparty, needsAmount, needsReason, needsInstitution bool
	registry                                                      bool // IdentityRegistry call, no instruction id
}

var kinds = map[string]kindSpec{
	KindIssue:              {needsAmount: true},
	KindRedeem:             {needsAmount: true},
	KindBookTransfer:       {needsCounterparty: true, needsAmount: true, needsInstitution: true},
	KindPledge:             {needsCounterparty: true, needsAmount: true},
	KindReleasePledge:      {needsCounterparty: true, needsAmount: true},
	KindSeize:              {needsAmount: true},
	KindReleaseSeizure:     {needsAmount: true},
	KindRestrict:           {needsAmount: true, needsReason: true},
	KindReleaseRestriction: {needsAmount: true, needsReason: true},
	KindRegisterInvestor:   {needsInstitution: true, registry: true},
	KindSetVerified:        {registry: true},
}

// Input is the body of POST /api/requests.
//
// Wallet is the wallet the operation is about: the recipient of an issue, the sender of a transfer,
// the holder of an encumbrance, or the investor being registered. Counterparty is the transfer
// recipient or the pledgee. Institution is the institution that acts (bookTransfer) or that the
// investor is registered under (registerInvestor).
type Input struct {
	Kind         string  `json:"kind"`
	Wallet       string  `json:"wallet"`
	Counterparty string  `json:"counterparty,omitempty"`
	Amount       string  `json:"amount,omitempty"`
	Reason       *uint16 `json:"reason,omitempty"`
	Institution  string  `json:"institution,omitempty"`
	InvestorRef  string  `json:"investorRef,omitempty"`
	Verified     *bool   `json:"verified,omitempty"`
	CallbackURL  string  `json:"callbackUrl,omitempty"`
}

// ValidationError is returned for a request the API should answer with 400.
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

func invalid(format string, args ...any) error { return &ValidationError{fmt.Sprintf(format, args...)} }

// Normalize checks the input and rewrites addresses and numbers into one canonical form,
// so that the idempotency hash does not depend on letter case or leading zeros.
func (in *Input) Normalize() error {
	spec, ok := kinds[in.Kind]
	if !ok {
		return invalid("unknown kind %q", in.Kind)
	}
	if !common.IsHexAddress(in.Wallet) {
		return invalid("wallet must be an address")
	}
	in.Wallet = common.HexToAddress(in.Wallet).Hex()
	if spec.needsCounterparty {
		if !common.IsHexAddress(in.Counterparty) {
			return invalid("counterparty must be an address")
		}
		in.Counterparty = common.HexToAddress(in.Counterparty).Hex()
		if in.Counterparty == in.Wallet {
			return invalid("wallet and counterparty must differ")
		}
	} else {
		in.Counterparty = ""
	}
	if spec.needsAmount {
		amount, ok := new(big.Int).SetString(strings.TrimSpace(in.Amount), 10)
		if !ok || amount.Sign() <= 0 || amount.BitLen() > 256 {
			return invalid("amount must be a positive whole number")
		}
		in.Amount = amount.String()
	} else {
		in.Amount = ""
	}
	if spec.needsReason {
		if in.Reason == nil {
			return invalid("reason is required for %s", in.Kind)
		}
	} else {
		in.Reason = nil
	}
	in.Institution = strings.TrimSpace(in.Institution)
	if spec.needsInstitution {
		if in.Institution == "" || len(in.Institution) > 32 {
			return invalid("institution must be 1 to 32 bytes")
		}
	} else {
		in.Institution = ""
	}
	in.InvestorRef = strings.TrimSpace(in.InvestorRef)
	if in.Kind == KindRegisterInvestor {
		if in.InvestorRef == "" {
			return invalid("investorRef is required to register an investor")
		}
	} else {
		in.InvestorRef = ""
	}
	if in.Kind == KindSetVerified {
		if in.Verified == nil {
			return invalid("verified is required for setVerified")
		}
	} else {
		in.Verified = nil
	}
	if in.CallbackURL != "" {
		u, err := url.Parse(in.CallbackURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return invalid("callbackUrl must be an http(s) URL")
		}
	}
	return nil
}

// Hash identifies the request body for idempotency checks. Call it after Normalize.
func (in Input) Hash() string {
	raw, _ := json.Marshal(in) // field order is fixed by the struct
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// HasInstruction reports whether the request runs a token operation that consumes an instruction id.
func (in Input) HasInstruction() bool { return !kinds[in.Kind].registry }

// InvestorID is what the registry stores instead of personal data: the hash of the institution's reference.
func (in Input) InvestorID() common.Hash {
	return crypto.Keccak256Hash([]byte(in.InvestorRef))
}

// InstructionLabel is the readable instruction number for a request id, stored on chain as bytes32.
func InstructionLabel(id int64, created time.Time) string {
	return fmt.Sprintf("REQ-%s-%06d", created.Format("060102"), id)
}

func InstructionID(label string) common.Hash { return common.Hash(chain.Bytes32(label)) }

// Request is a stored request as the API returns it.
type Request struct {
	ID          int64           `json:"id"`
	Kind        string          `json:"kind"`
	Params      Input           `json:"params"`
	Instruction *string         `json:"instruction"`
	Status      string          `json:"status"`
	Signer      *string         `json:"signer"`
	Nonce       *int64          `json:"nonce"`
	TxHash      *string         `json:"txHash"`
	BlockNumber *int64          `json:"blockNumber"`
	GasUsed     *int64          `json:"gasUsed"`
	Error       *string         `json:"error"`
	CreatedAt   time.Time       `json:"createdAt"`
	SignedAt    *time.Time      `json:"signedAt"`
	SentAt      *time.Time      `json:"sentAt"`
	FinishedAt  *time.Time      `json:"finishedAt"`
	Timeline    []TimelineEntry `json:"timeline,omitempty"`
	Callbacks   []Callback      `json:"callbacks,omitempty"`
}

type TimelineEntry struct {
	Status string    `json:"status"`
	Note   *string   `json:"note"`
	At     time.Time `json:"at"`
}

type Callback struct {
	ID          int64      `json:"id"`
	URL         string     `json:"url"`
	Status      string     `json:"status"`
	Attempts    int        `json:"attempts"`
	LastError   *string    `json:"lastError"`
	DeliveredAt *time.Time `json:"deliveredAt"`
}

// ErrKeyReused means the idempotency key was already used with a different body.
var ErrKeyReused = errors.New("idempotency key was already used for a different request")

// Final statuses.
func Final(status string) bool {
	return status == "executed" || status == "failed" || status == "rejected"
}
