package main

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/bcdy19/sto-ledger/internal/chain"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

// balances prints each investor's balance split into available and encumbered units.
func (d *demo) balances() {
	call := &bind.CallOpts{Context: d.ctx}
	header := []string{"투자자", "기관", "총잔고", "처분가능", "질권", "압류", "처분제한"}
	rows := [][]string{header}
	for _, inv := range []investor{d.alice, d.bob, d.carol} {
		row := []string{inv.name, text32(inv.institution)}
		for _, read := range []func(*bind.CallOpts, common.Address) (*big.Int, error){
			d.token.BalanceOf, d.token.AvailableOf, d.token.PledgedOf, d.token.SeizedOf, d.token.RestrictedTotalOf,
		} {
			v, err := read(call, inv.addr)
			if err != nil {
				row = append(row, "?")
				continue
			}
			row = append(row, commas(v))
		}
		rows = append(rows, row)
	}
	printTable(rows)

	var institutions []string
	for _, inst := range [][32]byte{instA, instB} {
		v, err := d.token.InstitutionBalance(call, inst)
		if err != nil {
			continue
		}
		institutions = append(institutions, fmt.Sprintf("%s %s", text32(inst), commas(v)))
	}
	supply, _ := d.token.TotalSupply(call)
	fmt.Printf("    기관별 합계: %s · 총발행 %s\n", strings.Join(institutions, " / "), commas(supply))
}

// printTable left-aligns the first two columns and right-aligns the numbers.
// Hangul takes two terminal cells, so widths are measured in cells rather than runes.
func printTable(rows [][]string) {
	widths := make([]int, len(rows[0]))
	for _, row := range rows {
		for i, cell := range row {
			widths[i] = max(widths[i], cellWidth(cell))
		}
	}
	for _, row := range rows {
		var b strings.Builder
		b.WriteString("    ")
		for i, cell := range row {
			gap := strings.Repeat(" ", widths[i]-cellWidth(cell))
			if i < 2 {
				b.WriteString(cell + gap)
			} else {
				b.WriteString(gap + cell)
			}
			b.WriteString("  ")
		}
		fmt.Println(strings.TrimRight(b.String(), " "))
	}
}

func cellWidth(s string) int {
	w := 0
	for _, r := range s {
		if r >= 0x1100 && (r <= 0x115f || (r >= 0x2e80 && r <= 0xa4cf) || (r >= 0xac00 && r <= 0xd7a3) || (r >= 0xf900 && r <= 0xfaff)) {
			w += 2
		} else {
			w++
		}
	}
	return w
}

// format renders revert arguments and call data: known wallets by name, ids as text, numbers with commas.
func (d *demo) format(v any) string {
	switch x := v.(type) {
	case common.Address:
		if name, ok := d.names[x]; ok {
			return name
		}
		return shortAddress(x)
	case *big.Int:
		return commas(x)
	case [32]byte:
		return text32(x)
	default:
		return fmt.Sprint(v)
	}
}

func commas(v *big.Int) string {
	if v == nil {
		return "?"
	}
	s := v.String()
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		return "-" + s
	}
	return s
}

func bytes32(s string) [32]byte { return chain.Bytes32(s) }

// text32 shows readable codes as text and shortens hashes.
func text32(b [32]byte) string {
	if s := chain.Text32(b); !strings.HasPrefix(s, "0x") || len(s) != 66 {
		return s
	}
	return shortHash(common.Hash(b))
}

func shortHash(h common.Hash) string {
	hex := h.Hex()
	return hex[:10] + "…"
}

func shortAddress(a common.Address) string {
	hex := a.Hex()
	return hex[:6] + "…" + hex[len(hex)-4:]
}
