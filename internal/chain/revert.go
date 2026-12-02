// Package chain holds helpers shared by the Go services that talk to the token contracts.
package chain

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/rpc"
)

// Revert is a decoded Solidity custom error, e.g. InsufficientAvailable(holder, 200, 201).
type Revert struct {
	Name   string
	Inputs abi.Arguments
	Values []any
}

// Value returns the argument with the given name, or nil.
func (r *Revert) Value(name string) any {
	for i, in := range r.Inputs {
		if in.Name == name && i < len(r.Values) {
			return r.Values[i]
		}
	}
	return nil
}

// Format renders the error with named arguments; format turns each value into text.
func (r *Revert) Format(format func(any) string) string {
	parts := make([]string, len(r.Values))
	for i, v := range r.Values {
		parts[i] = r.Inputs[i].Name + "=" + format(v)
	}
	return r.Name + "(" + strings.Join(parts, ", ") + ")"
}

func (r *Revert) Error() string {
	return r.Format(func(v any) string { return fmt.Sprint(v) })
}

// DecodeRevert extracts the custom error from a failed eth_call or eth_estimateGas.
// Nodes put the revert payload in the JSON-RPC error's data field (Besu needs --revert-reason-enabled).
func DecodeRevert(err error, contract *abi.ABI) (*Revert, bool) {
	var dataErr rpc.DataError
	if !errors.As(err, &dataErr) {
		return nil, false
	}
	hexData, ok := dataErr.ErrorData().(string)
	if !ok {
		return nil, false
	}
	data, decodeErr := hexutil.Decode(hexData)
	if decodeErr != nil || len(data) < 4 {
		return nil, false
	}
	abiErr, lookupErr := contract.ErrorByID([4]byte(data[:4]))
	if lookupErr != nil {
		return nil, false
	}
	values, unpackErr := abiErr.Inputs.Unpack(data[4:])
	if unpackErr != nil {
		return nil, false
	}
	return &Revert{Name: abiErr.Name, Inputs: abiErr.Inputs, Values: values}, true
}
