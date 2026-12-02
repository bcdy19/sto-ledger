package chain

import (
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

func TestText32RoundTrip(t *testing.T) {
	if got := Text32(Bytes32("INST-A")); got != "INST-A" {
		t.Fatalf("got %q", got)
	}
}

func TestText32FallsBackToHex(t *testing.T) {
	h := crypto.Keccak256Hash([]byte("investor-alice"))
	if got := Text32(h); got != h.Hex() {
		t.Fatalf("got %q, want %s", got, h.Hex())
	}
	if got := Text32([32]byte{}); got != "0x0000000000000000000000000000000000000000000000000000000000000000" {
		t.Fatalf("zero value: %q", got)
	}
}
