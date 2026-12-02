package ops

import (
	"crypto/ecdsa"

	"github.com/bcdy19/sto-ledger/internal/devkeys"
)

// Keys holds the accounts the processor signs with: the registry operator, and one agent per
// account institution (book transfers must be sent by the agent of the sender's institution).
type Keys struct {
	Operator *ecdsa.PrivateKey
	Agents   map[string]*ecdsa.PrivateKey
}

// LocalKeys are the derived keys of the local network (see devkeys). Never use them elsewhere.
func LocalKeys() Keys {
	return Keys{
		Operator: devkeys.Key("operator"),
		Agents: map[string]*ecdsa.PrivateKey{
			"INST-A": devkeys.Key("agent-inst-a"),
			"INST-B": devkeys.Key("agent-inst-b"),
		},
	}
}
