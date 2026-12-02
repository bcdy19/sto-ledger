package ledger

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

// BlockRef is what the indexer needs to know about a block.
type BlockRef struct {
	Number uint64
	Hash   common.Hash
	Time   time.Time
}

// ChainReader is the part of a node the indexer reads from.
type ChainReader interface {
	BlockNumber(ctx context.Context) (uint64, error)
	Block(ctx context.Context, number uint64) (BlockRef, error)
	// Finalized returns the newest block the chain treats as final (the "finalized" tag).
	Finalized(ctx context.Context) (uint64, error)
	FilterLogs(ctx context.Context, q ethereum.FilterQuery) ([]types.Log, error)
}

// RPCChain reads block hashes as the node reports them.
//
// Besu computes a QBFT block hash without the commit seals in extraData, so hashing the
// header again with go-ethereum's types.Header.Hash gives a different value. Only the
// node's own "hash" field matches what logs and later queries refer to.
type RPCChain struct {
	*ethclient.Client
}

func (c RPCChain) Block(ctx context.Context, number uint64) (BlockRef, error) {
	var raw *struct {
		Hash      common.Hash    `json:"hash"`
		Timestamp hexutil.Uint64 `json:"timestamp"`
	}
	if err := c.Client.Client().CallContext(ctx, &raw, "eth_getBlockByNumber", hexutil.EncodeUint64(number), false); err != nil {
		return BlockRef{}, err
	}
	if raw == nil {
		return BlockRef{}, fmt.Errorf("block %d not found", number)
	}
	return BlockRef{Number: number, Hash: raw.Hash, Time: time.Unix(int64(raw.Timestamp), 0).UTC()}, nil
}

func (c RPCChain) Finalized(ctx context.Context) (uint64, error) {
	var raw *struct {
		Number hexutil.Uint64 `json:"number"`
	}
	if err := c.Client.Client().CallContext(ctx, &raw, "eth_getBlockByNumber", "finalized", false); err != nil {
		return 0, err
	}
	if raw == nil {
		return 0, fmt.Errorf("node has no finalized block yet")
	}
	return uint64(raw.Number), nil
}

type headerReader interface {
	BlockNumber(ctx context.Context) (uint64, error)
	HeaderByNumber(ctx context.Context, number *big.Int) (*types.Header, error)
	FilterLogs(ctx context.Context, q ethereum.FilterQuery) ([]types.Log, error)
}

// HeaderChain hashes headers locally. That is correct for go-ethereum chains such as the
// simulated backend used in tests, but not for Besu QBFT (use RPCChain there).
type HeaderChain struct {
	headerReader
}

func NewHeaderChain(r headerReader) HeaderChain { return HeaderChain{r} }

func (c HeaderChain) Block(ctx context.Context, number uint64) (BlockRef, error) {
	h, err := c.HeaderByNumber(ctx, new(big.Int).SetUint64(number))
	if err != nil {
		return BlockRef{}, err
	}
	return BlockRef{Number: number, Hash: h.Hash(), Time: time.Unix(int64(h.Time), 0).UTC()}, nil
}

func (c HeaderChain) Finalized(ctx context.Context) (uint64, error) {
	h, err := c.HeaderByNumber(ctx, big.NewInt(int64(rpc.FinalizedBlockNumber)))
	if err != nil {
		return 0, err
	}
	return h.Number.Uint64(), nil
}
