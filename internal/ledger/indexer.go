package ledger

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

// ErrCursorMismatch means the block the ledger last indexed is no longer on the chain:
// the local network was reset, or a reorg went deeper than the confirmation depth.
var ErrCursorMismatch = errors.New("indexed block is no longer on the chain")

type Indexer struct {
	Chain      ChainReader
	Store      *Store
	Decoder    *Decoder
	ChainID    uint64
	Token      common.Address
	StartBlock uint64
	// Blocks to stay behind the head. 0 suits QBFT, where a block is final once it exists.
	Confirmations uint64
	// Finalized indexes only up to the "finalized" block instead (public chains such as Sepolia),
	// so the book never has to undo a reorganised block.
	Finalized bool
	// Maximum blocks per eth_getLogs request.
	Span uint64
	Log  *slog.Logger
}

// Sync indexes every block up to the confirmed head and returns the last indexed block.
func (ix *Indexer) Sync(ctx context.Context) (uint64, error) {
	cursor, err := ix.Store.Cursor(ctx, ix.ChainID, ix.Token)
	if err != nil {
		return 0, err
	}
	next := ix.StartBlock
	if cursor != nil {
		block, err := ix.Chain.Block(ctx, cursor.Block)
		if err != nil {
			return cursor.Block, fmt.Errorf("check block %d: %w", cursor.Block, err)
		}
		if block.Hash != cursor.Hash {
			return cursor.Block, fmt.Errorf("%w: block %d was %s, now %s", ErrCursorMismatch, cursor.Block, cursor.Hash.Hex(), block.Hash.Hex())
		}
		next = cursor.Block + 1
	}

	safe, err := ix.safeHead(ctx)
	if err != nil {
		return 0, err
	}
	last := next - 1
	span := max(ix.Span, 1)
	for from := next; from <= safe; from += span {
		to := min(from+span-1, safe)
		end, err := ix.indexRange(ctx, cursor, from, to)
		if err != nil {
			return last, err
		}
		cursor, last = &end, to
	}
	return last, nil
}

// safeHead is the newest block the indexer may apply.
func (ix *Indexer) safeHead(ctx context.Context) (uint64, error) {
	if ix.Finalized {
		return ix.Chain.Finalized(ctx)
	}
	head, err := ix.Chain.BlockNumber(ctx)
	if err != nil || head < ix.Confirmations {
		return 0, err
	}
	return head - ix.Confirmations, nil
}

func (ix *Indexer) indexRange(ctx context.Context, prev *Cursor, from, to uint64) (Cursor, error) {
	logs, err := ix.Chain.FilterLogs(ctx, ethereum.FilterQuery{
		FromBlock: new(big.Int).SetUint64(from),
		ToBlock:   new(big.Int).SetUint64(to),
		Addresses: ix.Decoder.Addresses(),
	})
	if err != nil {
		return Cursor{}, fmt.Errorf("get logs %d-%d: %w", from, to, err)
	}
	events := make([]Event, 0, len(logs))
	blockTimes := map[uint64]time.Time{}
	for _, l := range logs {
		if l.Removed {
			continue
		}
		ev, ok, err := ix.Decoder.Decode(l)
		if err != nil {
			return Cursor{}, err
		}
		if !ok {
			continue
		}
		if _, seen := blockTimes[l.BlockNumber]; !seen {
			block, err := ix.Chain.Block(ctx, l.BlockNumber)
			if err != nil {
				return Cursor{}, err
			}
			if block.Hash != l.BlockHash {
				return Cursor{}, fmt.Errorf("block %d changed while indexing", l.BlockNumber)
			}
			blockTimes[l.BlockNumber] = block.Time
		}
		events = append(events, ev)
	}
	end, err := ix.Chain.Block(ctx, to)
	if err != nil {
		return Cursor{}, err
	}
	next := Cursor{Block: to, Hash: end.Hash}
	if err := ix.Store.Apply(ctx, ix.ChainID, ix.Token, prev, events, blockTimes, next); err != nil {
		return Cursor{}, err
	}
	if len(events) > 0 && ix.Log != nil {
		ix.Log.Info("indexed", "from", from, "to", to, "events", len(events))
	}
	return next, nil
}

// Run syncs until the context ends. A cursor mismatch stops it: the book must be rebuilt, not patched.
func (ix *Indexer) Run(ctx context.Context, every time.Duration) error {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		if _, err := ix.Sync(ctx); err != nil {
			if errors.Is(err, ErrCursorMismatch) || ctx.Err() != nil {
				return err
			}
			if errors.Is(err, ErrCursorMoved) {
				continue // rebuilt underneath us: start over from the new cursor right away
			}
			if ix.Log != nil {
				ix.Log.Warn("sync failed, retrying", "err", err)
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
