package deployment

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "3643.json")
	body := `{"chainId":3643,"startBlock":20,"operator":"0x77AB3BF59277027920dC46a5f95ce47d49370E64",
		"identityRegistry":"0xc21c02B3582C02022559322479fA2c54a5C60F95","securityToken":"0xc0652e2F83cd18bb477267A9024fFDC8eE53fAb2"}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if d.ChainID != 3643 || d.StartBlock != 20 || d.SecurityToken.Hex() != "0xc0652e2F83cd18bb477267A9024fFDC8eE53fAb2" {
		t.Fatalf("unexpected deployment: %+v", d)
	}
}

func TestLoadRejectsIncompleteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.json")
	if err := os.WriteFile(path, []byte(`{"chainId":3643}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected an error for a file without addresses")
	}
}
