// Package deployment reads the address file written by contracts/script/Deploy.s.sol.
package deployment

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/ethereum/go-ethereum/common"
)

type Deployment struct {
	ChainID    uint64         `json:"chainId"`
	StartBlock uint64         `json:"startBlock"`
	Operator   common.Address `json:"operator"`
	// Agents appointed at deployment; zero when none.
	AgentInstA       common.Address `json:"agentInstA"`
	AgentInstB       common.Address `json:"agentInstB"`
	IdentityRegistry common.Address `json:"identityRegistry"`
	SecurityToken    common.Address `json:"securityToken"`
}

func Load(path string) (Deployment, error) {
	var d Deployment
	raw, err := os.ReadFile(path)
	if err != nil {
		return d, fmt.Errorf("read deployment file: %w", err)
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		return d, fmt.Errorf("parse %s: %w", path, err)
	}
	if d.ChainID == 0 || d.SecurityToken == (common.Address{}) || d.IdentityRegistry == (common.Address{}) {
		return d, fmt.Errorf("%s is missing chainId or contract addresses", path)
	}
	return d, nil
}
