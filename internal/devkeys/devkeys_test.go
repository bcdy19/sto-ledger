package devkeys

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// The Makefile derives the operator key with `cast keccak sto-ledger/local/operator`; both must agree.
func TestOperatorMatchesCastDerivation(t *testing.T) {
	want := common.HexToAddress("0x77AB3BF59277027920dC46a5f95ce47d49370E64")
	if got := Address("operator"); got != want {
		t.Fatalf("operator address = %s, want %s", got, want)
	}
}

func TestNamesGiveDistinctKeys(t *testing.T) {
	if Address("alice") == Address("bob") {
		t.Fatal("different names must give different accounts")
	}
}

func TestKeylessAddressesAreStableAndDistinct(t *testing.T) {
	if Keyless("alice") != Keyless("alice") || Keyless("alice") == Keyless("bob") {
		t.Fatal("keyless addresses must be stable per name and differ between names")
	}
	if Keyless("alice") == Address("alice") {
		t.Fatal("the keyless wallet must not be the local key's wallet")
	}
}
