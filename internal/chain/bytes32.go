package chain

import (
	"strings"
	"unicode/utf8"

	"github.com/ethereum/go-ethereum/common"
)

// Bytes32 stores a short readable code (institution, instruction number) right-padded with zeros.
func Bytes32(s string) [32]byte {
	var b [32]byte
	if len(s) > len(b) {
		panic("chain.Bytes32: " + s + " is longer than 32 bytes")
	}
	copy(b[:], s)
	return b
}

// Text32 reverses Bytes32. Values that are not printable text, such as hashes, come back as 0x hex.
func Text32(b [32]byte) string {
	s := strings.TrimRight(string(b[:]), "\x00")
	printable := s != "" && utf8.ValidString(s) && !strings.ContainsFunc(s, func(r rune) bool {
		return r < 0x20 || r == 0x7f || r == utf8.RuneError || r == 0
	})
	if printable {
		return s
	}
	return common.Hash(b).Hex()
}
