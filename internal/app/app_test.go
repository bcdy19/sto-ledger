package app

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/bcdy19/sto-ledger/internal/deployment"
	"github.com/bcdy19/sto-ledger/internal/devkeys"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestSigningKeysOnAPublicChain(t *testing.T) {
	operator, _ := crypto.GenerateKey()
	agent, _ := crypto.GenerateKey()
	dep := deployment.Deployment{
		ChainID:    SepoliaChainID,
		Operator:   crypto.PubkeyToAddress(operator.PublicKey),
		AgentInstA: crypto.PubkeyToAddress(agent.PublicKey),
	}
	raw := hex.EncodeToString(crypto.FromECDSA(operator))

	t.Setenv("OPERATOR_PRIVATE_KEY", "")
	if _, ok, err := signingKeys(dep); ok || err != nil {
		t.Fatalf("without a key: ok=%v err=%v; want requests stored but not sent", ok, err)
	}

	t.Setenv("OPERATOR_PRIVATE_KEY", raw) // MetaMask style, no 0x
	t.Setenv("AGENT_INST_A_PRIVATE_KEY", "0x"+hex.EncodeToString(crypto.FromECDSA(agent)))
	keys, ok, err := signingKeys(dep)
	if err != nil || !ok || keys.Agents["INST-A"] == nil || keys.Agents["INST-B"] != nil {
		t.Fatalf("keys=%+v ok=%v err=%v", keys, ok, err)
	}

	other, _ := crypto.GenerateKey()
	t.Setenv("OPERATOR_PRIVATE_KEY", hex.EncodeToString(crypto.FromECDSA(other)))
	if _, _, err := signingKeys(dep); err == nil || !strings.Contains(err.Error(), "expects") {
		t.Fatalf("a key for another account must be refused, got %v", err)
	}

	t.Setenv("OPERATOR_PRIVATE_KEY", "not-a-key-secret-value")
	_, _, err = signingKeys(dep)
	if err == nil || strings.Contains(err.Error(), "secret-value") {
		t.Fatalf("an invalid key must fail without echoing it: %v", err)
	}
}

func TestFinalityModes(t *testing.T) {
	for _, c := range []struct {
		mode    string
		chainID uint64
		want    bool
	}{{"auto", LocalChainID, false}, {"auto", SepoliaChainID, true}, {"latest", SepoliaChainID, false}, {"finalized", LocalChainID, true}} {
		got, err := finality(c.mode, c.chainID)
		if err != nil || got != c.want {
			t.Errorf("finality(%s, %d) = %v, %v", c.mode, c.chainID, got, err)
		}
	}
	if _, err := finality("safe", SepoliaChainID); err == nil {
		t.Error("unknown modes must be refused")
	}
}

func TestSepoliaLabelsUseKeylessInvestors(t *testing.T) {
	operator := common.HexToAddress("0x19548fa6BE280461AF9aAe5841ab7594E4F91395")
	got := labels(deployment.Deployment{ChainID: SepoliaChainID, Operator: operator})
	if got[operator] != "operator" || got[devkeys.Keyless("alice")] != "alice" || got[devkeys.Address("alice")] != "" {
		t.Fatalf("labels = %v", got)
	}
}
