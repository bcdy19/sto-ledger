package ops

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"github.com/bcdy19/sto-ledger/internal/chain"
	"github.com/bcdy19/sto-ledger/internal/contracts"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Chain is what the processor needs from a node; ethclient and the simulated backend both fit.
type Chain interface {
	ethereum.ContractCaller
	ethereum.GasEstimator
	ethereum.GasPricer
	ethereum.TransactionSender
	ethereum.LogFilterer
	TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error)
	PendingNonceAt(ctx context.Context, account common.Address) (uint64, error)
}

type Processor struct {
	DB       *pgxpool.Pool
	Chain    Chain
	ChainID  *big.Int
	Token    common.Address
	Registry common.Address
	// First block to search when looking an instruction up on chain (the deployment block).
	FromBlock uint64
	Keys      Keys
	// A sent transaction without a receipt after this long is broadcast again (same bytes, same hash).
	RebroadcastAfter time.Duration
	Callbacks        *Deliverer
	Log              *slog.Logger

	tokenABI, registryABI *abi.ABI
}

func (p *Processor) init() error {
	if p.tokenABI != nil {
		return nil
	}
	var err error
	if p.tokenABI, err = contracts.SecurityTokenMetaData.GetAbi(); err != nil {
		return err
	}
	p.registryABI, err = contracts.IdentityRegistryMetaData.GetAbi()
	return err
}

// Run processes requests until the context ends.
func (p *Processor) Run(ctx context.Context, every time.Duration) error {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		if err := p.Step(ctx); err != nil && ctx.Err() == nil && p.Log != nil {
			p.Log.Warn("request processing", "err", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

// Step records receipts of sent requests, prepares every new request that is free to go,
// (re)broadcasts signed ones and delivers due callbacks. Tests call it directly between blocks.
func (p *Processor) Step(ctx context.Context) error {
	if err := p.init(); err != nil {
		return err
	}
	// Receipts first: a finished request may unblock the next request on the same wallet.
	if err := p.confirmSent(ctx); err != nil {
		return err
	}
	for range 50 {
		worked, err := p.prepareNext(ctx)
		if err != nil {
			return err
		}
		if !worked {
			break
		}
	}
	if err := p.broadcastSigned(ctx); err != nil {
		return err
	}
	if p.Callbacks != nil {
		if _, err := p.Callbacks.Step(ctx); err != nil {
			return err
		}
	}
	return nil
}

type call struct {
	to     common.Address
	data   []byte
	signer *ecdsa.PrivateKey
}

// build turns a request into contract call data and picks the account that must send it.
func (p *Processor) build(in Input, instructionID common.Hash) (call, error) {
	amount, _ := new(big.Int).SetString(in.Amount, 10)
	wallet, counterparty := common.HexToAddress(in.Wallet), common.HexToAddress(in.Counterparty)
	c := call{to: p.Token, signer: p.Keys.Operator}
	var err error
	switch in.Kind {
	case KindIssue:
		c.data, err = p.tokenABI.Pack("issue", instructionID, wallet, amount)
	case KindRedeem:
		c.data, err = p.tokenABI.Pack("redeem", instructionID, wallet, amount)
	case KindBookTransfer:
		agent, ok := p.Keys.Agents[in.Institution]
		if !ok {
			return c, fmt.Errorf("no agent key for institution %s", in.Institution)
		}
		c.signer = agent
		c.data, err = p.tokenABI.Pack("bookTransfer", instructionID, wallet, counterparty, amount)
	case KindPledge:
		c.data, err = p.tokenABI.Pack("pledge", instructionID, wallet, counterparty, amount)
	case KindReleasePledge:
		c.data, err = p.tokenABI.Pack("releasePledge", instructionID, wallet, counterparty, amount)
	case KindSeize:
		c.data, err = p.tokenABI.Pack("seize", instructionID, wallet, amount)
	case KindReleaseSeizure:
		c.data, err = p.tokenABI.Pack("releaseSeizure", instructionID, wallet, amount)
	case KindRestrict:
		c.data, err = p.tokenABI.Pack("restrict", instructionID, wallet, *in.Reason, amount)
	case KindReleaseRestriction:
		c.data, err = p.tokenABI.Pack("releaseRestriction", instructionID, wallet, *in.Reason, amount)
	case KindRegisterInvestor:
		c.to = p.Registry
		c.data, err = p.registryABI.Pack("register", wallet, in.InvestorID(), chain.Bytes32(in.Institution))
	case KindSetVerified:
		c.to = p.Registry
		c.data, err = p.registryABI.Pack("setVerified", wallet, *in.Verified)
	default:
		err = fmt.Errorf("unknown kind %s", in.Kind)
	}
	return c, err
}

// prepareNext takes the oldest new request that no earlier open request shares a wallet with,
// checks it against the current chain state, and stores it as a signed transaction with the
// next nonce of its signer.
//
// The wallet rule keeps the preflight honest: it runs against confirmed state, so a request is
// only checked once everything queued before it on the same wallets has landed. Unrelated
// requests still go out together in one block.
// The signed bytes are committed before anything is broadcast, so a crash at any point
// leaves either nothing on chain or a transaction we can find and resend by hash.
func (p *Processor) prepareNext(ctx context.Context) (bool, error) {
	var worked bool
	var signedTx *types.Transaction
	var signedID int64
	err := pgx.BeginFunc(ctx, p.DB, func(tx pgx.Tx) error {
		var id int64
		var params []byte
		var instructionHex *string
		err := tx.QueryRow(ctx, `
			SELECT r.id, r.params, r.instruction_id FROM requests r
			WHERE r.status = 'requested' AND NOT EXISTS (
				SELECT 1 FROM requests o
				WHERE o.id < r.id AND o.status IN ('requested', 'signed', 'sent')
				  AND (o.params->>'wallet' IN (r.params->>'wallet', r.params->>'counterparty')
				       OR o.params->>'counterparty' IN (r.params->>'wallet', r.params->>'counterparty')))
			ORDER BY r.id LIMIT 1 FOR UPDATE OF r SKIP LOCKED`).Scan(&id, &params, &instructionHex)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		worked = true
		var in Input
		if err := json.Unmarshal(params, &in); err != nil {
			return err
		}
		var instructionID common.Hash
		if instructionHex != nil {
			instructionID = common.HexToHash(*instructionHex)
		}
		c, err := p.build(in, instructionID)
		if err != nil {
			return p.finish(ctx, tx, id, "rejected", finishFields{errText: err.Error()})
		}
		from := crypto.PubkeyToAddress(c.signer.PublicKey)

		gas, err := p.Chain.EstimateGas(ctx, ethereum.CallMsg{From: from, To: &c.to, Data: c.data})
		if err != nil {
			revert, ok := chain.DecodeRevert(err, p.abiFor(c.to))
			if !ok {
				return fmt.Errorf("preflight request %d: %w", id, err) // node trouble: keep it for the next round
			}
			if revert.Name == "DuplicateInstruction" {
				return p.recoverExecuted(ctx, tx, id, instructionID)
			}
			return p.finish(ctx, tx, id, "rejected", finishFields{errText: revert.Error()})
		}
		gasPrice, err := p.Chain.SuggestGasPrice(ctx)
		if err != nil {
			return err
		}
		nonce, err := p.allocateNonce(ctx, tx, from)
		if err != nil {
			return err
		}
		unsigned := types.NewTx(&types.LegacyTx{Nonce: nonce, GasPrice: gasPrice, Gas: gas + gas/5, To: &c.to, Data: c.data})
		signed, err := types.SignTx(unsigned, types.LatestSignerForChainID(p.ChainID), c.signer)
		if err != nil {
			return err
		}
		raw, err := signed.MarshalBinary()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE requests SET status = 'signed', signer = $2, nonce = $3, tx_hash = $4, raw_tx = $5,
			signed_at = now() WHERE id = $1`, id, from.Hex(), nonce, signed.Hash().Hex(), raw); err != nil {
			return err
		}
		if err := event(ctx, tx, id, "signed", fmt.Sprintf("nonce %d", nonce)); err != nil {
			return err
		}
		signedTx, signedID = signed, id
		return nil
	})
	if err != nil {
		return worked, err
	}
	if signedTx != nil {
		return true, p.broadcast(ctx, signedID, signedTx)
	}
	return worked, nil
}

func (p *Processor) abiFor(to common.Address) *abi.ABI {
	if to == p.Registry {
		return p.registryABI
	}
	return p.tokenABI
}

// allocateNonce hands out the signer's next nonce. The node's pending nonce wins when it is
// higher, which covers a first start and transactions the account sent outside this service.
func (p *Processor) allocateNonce(ctx context.Context, tx pgx.Tx, from common.Address) (uint64, error) {
	var stored *int64
	err := tx.QueryRow(ctx, `SELECT next_nonce FROM signer_nonces WHERE signer = $1 FOR UPDATE`, from.Hex()).Scan(&stored)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	pending, err := p.Chain.PendingNonceAt(ctx, from)
	if err != nil {
		return 0, err
	}
	nonce := pending
	if stored != nil && uint64(*stored) > nonce {
		nonce = uint64(*stored)
	}
	_, err = tx.Exec(ctx, `INSERT INTO signer_nonces (signer, next_nonce) VALUES ($1, $2)
		ON CONFLICT (signer) DO UPDATE SET next_nonce = EXCLUDED.next_nonce`, from.Hex(), nonce+1)
	return nonce, err
}

// recoverExecuted handles a request whose instruction id is already used on chain: it was
// executed by an earlier attempt (or by someone else with the same id). Find that transaction.
func (p *Processor) recoverExecuted(ctx context.Context, tx pgx.Tx, id int64, instructionID common.Hash) error {
	logs, err := p.Chain.FilterLogs(ctx, ethereum.FilterQuery{
		FromBlock: new(big.Int).SetUint64(p.FromBlock),
		Addresses: []common.Address{p.Token},
		Topics:    [][]common.Hash{nil, {instructionID}},
	})
	if err != nil {
		return err
	}
	if len(logs) == 0 {
		return p.finish(ctx, tx, id, "rejected", finishFields{errText: "instruction id already used on chain, but no event found"})
	}
	l := logs[0]
	f := finishFields{txHash: l.TxHash.Hex(), block: int64(l.BlockNumber), note: "이미 체인에서 실행된 지시 (재시도 중 확인)"}
	if receipt, err := p.Chain.TransactionReceipt(ctx, l.TxHash); err == nil {
		f.gasUsed = int64(receipt.GasUsed)
	}
	return p.finish(ctx, tx, id, "executed", f)
}

// broadcastSigned retries requests that were signed but never accepted by a node.
func (p *Processor) broadcastSigned(ctx context.Context) error {
	rows, err := p.DB.Query(ctx, `SELECT id, raw_tx FROM requests WHERE status = 'signed' ORDER BY nonce LIMIT 50`)
	if err != nil {
		return err
	}
	type pending struct {
		id  int64
		raw []byte
	}
	var list []pending
	for rows.Next() {
		var x pending
		if err := rows.Scan(&x.id, &x.raw); err != nil {
			rows.Close()
			return err
		}
		list = append(list, x)
	}
	rows.Close()
	for _, x := range list {
		var signed types.Transaction
		if err := signed.UnmarshalBinary(x.raw); err != nil {
			return err
		}
		if err := p.broadcast(ctx, x.id, &signed); err != nil {
			return err
		}
	}
	return nil
}

// broadcast sends the stored transaction. Sending the same bytes again is harmless:
// the node either knows the hash already or mines it once.
func (p *Processor) broadcast(ctx context.Context, id int64, signed *types.Transaction) error {
	err := p.Chain.SendTransaction(ctx, signed)
	if err != nil && nonceTooLow(err) {
		return p.resign(ctx, id, signed)
	}
	if err != nil && !alreadyKnown(err) {
		if _, dbErr := p.DB.Exec(ctx, `UPDATE requests SET send_attempts = send_attempts + 1 WHERE id = $1`, id); dbErr != nil {
			return dbErr
		}
		if p.Log != nil {
			p.Log.Warn("broadcast failed, will retry", "request", id, "err", err)
		}
		return nil
	}
	return pgx.BeginFunc(ctx, p.DB, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE requests SET status = 'sent', sent_at = now(), send_attempts = send_attempts + 1
			WHERE id = $1 AND status = 'signed'`, id)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return event(ctx, tx, id, "sent", "")
	})
}

// resign handles a nonce that another transaction from the same account took first (for example
// the demo script using the operator key). If our transaction has no receipt it can never be mined,
// so the request goes back to "requested" and is checked and signed again with a fresh nonce.
// The instruction id is unchanged, so this cannot execute the request twice.
func (p *Processor) resign(ctx context.Context, id int64, signed *types.Transaction) error {
	if _, err := p.Chain.TransactionReceipt(ctx, signed.Hash()); err == nil {
		return nil // it was mined after all; confirmSent will record it
	} else if !errors.Is(err, ethereum.NotFound) {
		return err
	}
	return pgx.BeginFunc(ctx, p.DB, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE requests SET status = 'requested', signer = NULL, nonce = NULL, tx_hash = NULL,
			raw_tx = NULL, signed_at = NULL, sent_at = NULL WHERE id = $1 AND status IN ('signed', 'sent')`, id)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return event(ctx, tx, id, "requested", fmt.Sprintf("논스 %d가 다른 트랜잭션에 쓰여 다시 서명", signed.Nonce()))
	})
}

func nonceTooLow(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "nonce too low") || strings.Contains(msg, "nonce_too_low")
}

func alreadyKnown(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "already known") || strings.Contains(msg, "known transaction")
}

// confirmSent records the outcome of every sent transaction that has a receipt.
func (p *Processor) confirmSent(ctx context.Context) error {
	rows, err := p.DB.Query(ctx, `SELECT id, tx_hash, raw_tx, sent_at, params FROM requests WHERE status = 'sent' ORDER BY id LIMIT 100`)
	if err != nil {
		return err
	}
	type sent struct {
		id     int64
		hash   string
		raw    []byte
		sentAt time.Time
		params []byte
	}
	var list []sent
	for rows.Next() {
		var x sent
		if err := rows.Scan(&x.id, &x.hash, &x.raw, &x.sentAt, &x.params); err != nil {
			rows.Close()
			return err
		}
		list = append(list, x)
	}
	rows.Close()

	for _, x := range list {
		receipt, err := p.Chain.TransactionReceipt(ctx, common.HexToHash(x.hash))
		if errors.Is(err, ethereum.NotFound) {
			if p.RebroadcastAfter > 0 && time.Since(x.sentAt) > p.RebroadcastAfter {
				var signed types.Transaction
				if err := signed.UnmarshalBinary(x.raw); err != nil {
					return err
				}
				if err := p.Chain.SendTransaction(ctx, &signed); err != nil && nonceTooLow(err) {
					if err := p.resign(ctx, x.id, &signed); err != nil {
						return err
					}
					continue
				} else if err != nil && !alreadyKnown(err) && p.Log != nil {
					p.Log.Warn("rebroadcast failed", "request", x.id, "err", err)
				}
				if err := pgx.BeginFunc(ctx, p.DB, func(tx pgx.Tx) error {
					if _, err := tx.Exec(ctx, `UPDATE requests SET sent_at = now(), send_attempts = send_attempts + 1 WHERE id = $1`, x.id); err != nil {
						return err
					}
					return event(ctx, tx, x.id, "sent", "영수증이 없어 같은 트랜잭션을 다시 전송")
				}); err != nil {
					return err
				}
			}
			continue
		}
		if err != nil {
			return err
		}
		f := finishFields{txHash: x.hash, block: receipt.BlockNumber.Int64(), gasUsed: int64(receipt.GasUsed)}
		status := "executed"
		if receipt.Status != types.ReceiptStatusSuccessful {
			status = "failed"
			var signed types.Transaction
			if err := signed.UnmarshalBinary(x.raw); err == nil {
				f.errText = p.failureReason(ctx, &signed, receipt)
			}
		}
		if err := pgx.BeginFunc(ctx, p.DB, func(tx pgx.Tx) error {
			return p.finish(ctx, tx, x.id, status, f)
		}); err != nil {
			return err
		}
	}
	return nil
}

// failureReason replays a reverted transaction just before its block to recover the custom error.
// Transactions earlier in the same block are not replayed, so this is a best effort.
func (p *Processor) failureReason(ctx context.Context, signed *types.Transaction, receipt *types.Receipt) string {
	from, err := types.Sender(types.LatestSignerForChainID(p.ChainID), signed)
	if err != nil {
		return "reverted on chain"
	}
	at := new(big.Int).Sub(receipt.BlockNumber, big.NewInt(1))
	_, err = p.Chain.CallContract(ctx, ethereum.CallMsg{From: from, To: signed.To(), Data: signed.Data(), Gas: signed.Gas()}, at)
	if revert, ok := chain.DecodeRevert(err, p.abiFor(*signed.To())); ok {
		return revert.Error() + " (reverted on chain)"
	}
	return "reverted on chain"
}

type finishFields struct {
	txHash  string
	block   int64
	gasUsed int64
	errText string
	note    string
}

// finish moves a request to a final status and, in the same transaction, queues its callback.
func (p *Processor) finish(ctx context.Context, tx pgx.Tx, id int64, status string, f finishFields) error {
	tag, err := tx.Exec(ctx, `UPDATE requests SET status = $2,
		tx_hash = coalesce(nullif($3, ''), tx_hash), block_number = nullif($4::bigint, 0), gas_used = nullif($5::bigint, 0),
		error = nullif($6, ''), finished_at = now()
		WHERE id = $1 AND status NOT IN ('executed', 'failed', 'rejected')`,
		id, status, f.txHash, f.block, f.gasUsed, f.errText)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	note := f.note
	if note == "" {
		note = f.errText
	}
	if err := event(ctx, tx, id, status, note); err != nil {
		return err
	}
	req, err := scanRequest(tx.QueryRow(ctx, `SELECT `+requestColumns+` FROM requests WHERE id = $1`, id))
	if err != nil {
		return err
	}
	if req.Params.CallbackURL == "" {
		return nil
	}
	payload, err := json.Marshal(callbackPayload(req))
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO callback_deliveries (request_id, url, payload) VALUES ($1, $2, $3)`,
		id, req.Params.CallbackURL, payload)
	return err
}

func event(ctx context.Context, tx pgx.Tx, id int64, status, note string) error {
	var n *string
	if note != "" {
		n = &note
	}
	_, err := tx.Exec(ctx, `INSERT INTO request_events (request_id, status, note) VALUES ($1, $2, $3)`, id, status, n)
	return err
}
