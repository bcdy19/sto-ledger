// Package devkeys derives the throwaway keys used on the local Besu network.
//
// Each key is keccak256("sto-ledger/local/<name>"), so the deploy script, the demo and the
// tests agree on the same accounts without storing private keys anywhere. Anyone can
// recompute them: they must never be used outside the local network.
package devkeys

import (
	"crypto/ecdsa"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

const prefix = "sto-ledger/local/"

// Key returns the local key for a role or investor name such as "operator" or "alice".
func Key(name string) *ecdsa.PrivateKey {
	key, err := crypto.ToECDSA(crypto.Keccak256([]byte(prefix + name)))
	if err != nil {
		// Only fails if the hash is zero or above the curve order, which does not happen for these labels.
		panic("devkeys: " + err.Error())
	}
	return key
}

// Address returns the account address of Key(name).
func Address(name string) common.Address {
	return crypto.PubkeyToAddress(Key(name).PublicKey)
}

// LocalNames are the accounts the demo uses; the console shows them by name on the local chain.
var LocalNames = []string{"operator", "agent-inst-a", "agent-inst-b", "alice", "bob", "carol", "bank"}

// Labels maps each local account to its name.
func Labels() map[common.Address]string {
	labels := make(map[common.Address]string, len(LocalNames))
	for _, name := range LocalNames {
		labels[Address(name)] = name
	}
	return labels
}

// Keyless returns an address taken from keccak256("sto-ledger/keyless/<name>"). No private key is
// known for it, so on a public testnet it can hold tokens that only the registry operator can move.
// The Sepolia demo uses these as investor and pledgee wallets.
func Keyless(name string) common.Address {
	return common.BytesToAddress(crypto.Keccak256([]byte("sto-ledger/keyless/" + name))[12:])
}

// KeylessNames are the investor and pledgee wallets of the Sepolia demo.
var KeylessNames = []string{"alice", "bob", "carol", "bank"}
