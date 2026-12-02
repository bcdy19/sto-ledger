package chain

import (
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/bcdy19/sto-ledger/internal/contracts"
	"github.com/ethereum/go-ethereum/common"
)

// Mirrors what Besu returns for a reverted eth_estimateGas.
type rpcError struct{ data string }

func (e rpcError) Error() string          { return "Execution reverted" }
func (e rpcError) ErrorData() interface{} { return e.data }

func TestDecodeCustomError(t *testing.T) {
	tokenABI, err := contracts.SecurityTokenMetaData.GetAbi()
	if err != nil {
		t.Fatal(err)
	}
	holder := common.HexToAddress("0x77AB3BF59277027920dC46a5f95ce47d49370E64")
	payload, err := tokenABI.Errors["InsufficientAvailable"].Inputs.Pack(holder, big.NewInt(200), big.NewInt(201))
	if err != nil {
		t.Fatal(err)
	}
	selector := tokenABI.Errors["InsufficientAvailable"].ID.Bytes()[:4]
	wrapped := fmt.Errorf("estimate gas: %w", rpcError{data: fmt.Sprintf("0x%x%x", selector, payload)})

	revert, ok := DecodeRevert(wrapped, tokenABI)
	if !ok {
		t.Fatal("expected the custom error to decode")
	}
	if revert.Name != "InsufficientAvailable" {
		t.Fatalf("name = %s", revert.Name)
	}
	if got := revert.Value("required").(*big.Int); got.Int64() != 201 {
		t.Fatalf("required = %s", got)
	}
	if revert.Value("holder").(common.Address) != holder {
		t.Fatal("holder mismatch")
	}
}

func TestDecodeIgnoresOtherErrors(t *testing.T) {
	tokenABI, _ := contracts.SecurityTokenMetaData.GetAbi()
	if _, ok := DecodeRevert(errors.New("connection refused"), tokenABI); ok {
		t.Fatal("plain errors carry no revert data")
	}
	if _, ok := DecodeRevert(rpcError{data: "0xdeadbeef"}, tokenABI); ok {
		t.Fatal("unknown selectors must not decode")
	}
}
