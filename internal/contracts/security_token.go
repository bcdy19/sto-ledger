// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contracts

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
	_ = time.Tick
	_ = context.Background
)

// SecurityTokenMetaData contains all meta data concerning the SecurityToken contract.
var SecurityTokenMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"name_\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"symbol_\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"securityCode_\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"registry\",\"type\":\"address\",\"internalType\":\"contractIdentityRegistry\"},{\"name\":\"admin\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"PAUSER_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"REGISTRAR_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"agentInstitution\",\"inputs\":[{\"name\":\"agent\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"institution\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"allowance\",\"inputs\":[{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"approve\",\"inputs\":[{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"availableOf\",\"inputs\":[{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"balanceOf\",\"inputs\":[{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"bookTransfer\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"decimals\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"encumberedOf\",\"inputs\":[{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"identityRegistry\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIdentityRegistry\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"institutionBalance\",\"inputs\":[{\"name\":\"institution\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"instructionUsed\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"issue\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"name\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"paused\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pledge\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"pledgee\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"pledgedOf\",\"inputs\":[{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pledgedTo\",\"inputs\":[{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"pledgee\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"redeem\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"releaseAndRedeem\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"reason\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"releaseAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"releaseAndTransfer\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"reason\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"releaseAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"releasePledge\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"pledgee\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"releaseRestriction\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"reason\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"releaseSeizure\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"callerConfirmation\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"restrict\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"reason\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"restrictedOf\",\"inputs\":[{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"reason\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"restrictedTotalOf\",\"inputs\":[{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"securityCode\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"seize\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"seizedOf\",\"inputs\":[{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"setAgent\",\"inputs\":[{\"name\":\"agent\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"institution\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"symbol\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalSupply\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transfer\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferFrom\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"unpause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"AgentSet\",\"inputs\":[{\"name\":\"agent\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"institution\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Approval\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"spender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"BookTransfer\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"from\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Issued\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"to\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"balanceAfter\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Paused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PledgeReleased\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"holder\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"pledgee\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"pledgedAfter\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Pledged\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"holder\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"pledgee\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"pledgedAfter\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Redeemed\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"from\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"balanceAfter\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Restricted\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"holder\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"reason\",\"type\":\"uint16\",\"indexed\":true,\"internalType\":\"uint16\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"restrictedAfter\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RestrictionReleased\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"holder\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"reason\",\"type\":\"uint16\",\"indexed\":true,\"internalType\":\"uint16\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"restrictedAfter\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Seized\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"holder\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"seizedAfter\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SeizureReleased\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"holder\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"seizedAfter\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Transfer\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Unpaused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AccessControlBadConfirmation\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AccessControlUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"neededRole\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"DuplicateInstruction\",\"inputs\":[{\"name\":\"instructionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"EmptyInstruction\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"EnforcedPause\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ExpectedPause\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InsufficientAllowance\",\"inputs\":[{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"allowed\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"required\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InsufficientAvailable\",\"inputs\":[{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"available\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"required\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InsufficientEncumbrance\",\"inputs\":[{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"encumbered\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"required\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"NotAgentFor\",\"inputs\":[{\"name\":\"agent\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"holder\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"NotVerified\",\"inputs\":[{\"name\":\"wallet\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"SameWallet\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ZeroAddress\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ZeroAmount\",\"inputs\":[]}]",
	Bin: "0x60a060405234801561001057600080fd5b5060405161257538038061257583398101604081905261002f91610231565b6001600160a01b038216158061004c57506001600160a01b038116155b1561006a5760405163d92e233d60e01b815260040160405180910390fd5b60026100768682610378565b5060036100838582610378565b5060046100908482610378565b506001600160a01b0382166080526100a96000826100b4565b505050505050610436565b6000828152602081815260408083206001600160a01b038516845290915281205460ff16610156576000838152602081815260408083206001600160a01b03861684529091529020805460ff1916600117905561010e3390565b6001600160a01b0316826001600160a01b0316847f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a450600161015a565b5060005b92915050565b634e487b7160e01b600052604160045260246000fd5b600082601f83011261018757600080fd5b81516001600160401b038111156101a0576101a0610160565b604051601f8201601f19908116603f011681016001600160401b03811182821017156101ce576101ce610160565b6040528181528382016020018510156101e657600080fd5b60005b82811015610205576020818601810151838301820152016101e9565b506000918101602001919091529392505050565b6001600160a01b038116811461022e57600080fd5b50565b600080600080600060a0868803121561024957600080fd5b85516001600160401b0381111561025f57600080fd5b61026b88828901610176565b602088015190965090506001600160401b0381111561028957600080fd5b61029588828901610176565b604088015190955090506001600160401b038111156102b357600080fd5b6102bf88828901610176565b93505060608601516102d081610219565b60808701519092506102e181610219565b809150509295509295909350565b600181811c9082168061030357607f821691505b60208210810361032357634e487b7160e01b600052602260045260246000fd5b50919050565b601f82111561037357806000526020600020601f840160051c810160208510156103505750805b601f840160051c820191505b81811015610370576000815560010161035c565b50505b505050565b81516001600160401b0381111561039157610391610160565b6103a58161039f84546102ef565b84610329565b6020601f8211600181146103d957600083156103c15750848201515b600019600385901b1c1916600184901b178455610370565b600084815260208120601f198516915b8281101561040957878501518255602094850194600190920191016103e9565b50848210156104275786840151600019600387901b60f8161c191681555b50505050600190811b01905550565b6080516120fa61047b600039600081816102d9015281816110400152818161133901528181611521015281816115b301528181611a4b0152611bcd01526120fa6000f3fe608060405234801561001057600080fd5b506004361061027f5760003560e01c80638456cb591161015c578063cc725158116100ce578063e1baef8311610087578063e1baef8314610616578063e63ab1e914610636578063e8ccab421461065d578063f02445bb14610670578063f68e955314610683578063ffeacc341461069857600080fd5b8063cc7251581461058c578063d546da901461059f578063d547741f146105b2578063dd62ed3e146105c5578063e16447c7146105f0578063e177c2511461060357600080fd5b806395d89b411161012057806395d89b41146104fb578063971fc87b14610503578063a217fddf1461052e578063a5775f6614610536578063a9059cbb14610556578063bd36927f1461056957600080fd5b80638456cb59146104a55780638584212d146104ad5780638a172ca5146104cd57806390e28cec146104d557806391d14854146104e857600080fd5b806336568abe116101f557806350b5ab98116101b957806350b5ab98146104165780635c975abb1461042957806370a082311461043457806375d14cfe146104545780637f85e9e71461046757806381771b1d1461047a57600080fd5b806336568abe146103c25780633f4ba83a146103d557806342a9d1f8146103dd578063455c9e0c146103f057806346ce44f01461040357600080fd5b806323b872dd1161024757806323b872dd1461032a578063248a9ca31461033d5780632c4d187b146103605780632f2ff15d14610380578063313ce5671461039557806332cf0b80146103af57600080fd5b806301ffc9a71461028457806306fdde03146102ac578063095ea7b3146102c1578063134e18f4146102d457806318160ddd14610313575b600080fd5b610297610292366004611cc0565b6106b8565b60405190151581526020015b60405180910390f35b6102b46106ef565b6040516102a39190611cf1565b6102976102cf366004611d5b565b61077d565b6102fb7f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b0390911681526020016102a3565b61031c60055481565b6040519081526020016102a3565b610297610338366004611d85565b61080a565b61031c61034b366004611dc2565b60009081526020819052604090206001015490565b61031c61036e366004611ddb565b600a6020526000908152604090205481565b61039361038e366004611df6565b6108b6565b005b61039d600081565b60405160ff90911681526020016102a3565b6103936103bd366004611e34565b6108e1565b6103936103d0366004611df6565b610978565b6103936109b0565b6103936103eb366004611e93565b6109e5565b6103936103fe366004611ed7565b610aed565b61031c610411366004611ddb565b610c1b565b610393610424366004611f0b565b610c5d565b60015460ff16610297565b61031c610442366004611ddb565b60066020526000908152604090205481565b610393610462366004611e93565b610ca5565b610393610475366004611f59565b610ce1565b61031c610488366004611f7e565b600b60209081526000928352604080842090915290825290205481565b610393610d15565b61031c6104bb366004611dc2565b600d6020526000908152604090205481565b6102b4610d47565b6103936104e3366004611f59565b610d54565b6102976104f6366004611df6565b610e39565b6102b4610e62565b61031c610511366004611fa8565b600860209081526000928352604080842090915290825290205481565b61031c600081565b61031c610544366004611ddb565b600e6020526000908152604090205481565b610297610564366004611d5b565b610e6f565b610297610577366004611dc2565b600f6020526000908152604090205460ff1681565b61039361059a366004611f59565b610e8d565b61031c6105ad366004611ddb565b610f47565b6103936105c0366004611df6565b610f75565b61031c6105d3366004611fa8565b600760209081526000928352604080842090915290825290205481565b6103936105fe366004611f59565b610f9a565b610393610611366004611d5b565b611160565b61031c610624366004611ddb565b60096020526000908152604090205481565b61031c7f65d7a28e3265b37a6474929f336521b332c1681b933f6cb9f3376673440d862a81565b61039361066b366004611ed7565b6111da565b61039361067e366004611ed7565b6112fa565b61031c6000805160206120a583398151915281565b61031c6106a6366004611ddb565b600c6020526000908152604090205481565b60006001600160e01b03198216637965db0b60e01b14806106e957506301ffc9a760e01b6001600160e01b03198316145b92915050565b600280546106fc90611fd2565b80601f016020809104026020016040519081016040528092919081815260200182805461072890611fd2565b80156107755780601f1061074a57610100808354040283529160200191610775565b820191906000526020600020905b81548152906001019060200180831161075857829003601f168201915b505050505081565b60006001600160a01b0383166107a65760405163d92e233d60e01b815260040160405180910390fd5b3360008181526007602090815260408083206001600160a01b03881680855290835292819020869055518581529192917f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925910160405180910390a350600192915050565b6000610814611431565b6001600160a01b038416600090815260076020908152604080832033845290915290205460001981146108a0578281101561087157338184604051630c95cf2760e11b81526004016108689392919061200c565b60405180910390fd5b61087b8382612043565b6001600160a01b03861660009081526007602090815260408083203384529091529020555b6108ab858585611457565b506001949350505050565b6000828152602081905260409020600101546108d1816116b3565b6108db83836116bd565b50505050565b6000805160206120a58339815191526108f9816116b3565b610901611431565b61090a8761174f565b610916878786866117bb565b610921868684611457565b846001600160a01b0316866001600160a01b0316887fe9afc0882f926b6f6a30ad89297aa3d4534cee03c8fe52b2fb642b569eaf02578560405161096791815260200190565b60405180910390a450505050505050565b6001600160a01b03811633146109a15760405163334bd91960e11b815260040160405180910390fd5b6109ab82826118b9565b505050565b7f65d7a28e3265b37a6474929f336521b332c1681b933f6cb9f3376673440d862a6109da816116b3565b6109e2611924565b50565b6000805160206120a58339815191526109fd816116b3565b610a05611431565b610a0e8561174f565b610a188483611976565b6001600160a01b0384166000908152600b6020908152604080832061ffff8716845290915281208054849290610a4f908490612056565b90915550506001600160a01b0384166000908152600c602052604081208054849290610a7c908490612056565b90915550506001600160a01b0384166000818152600b6020908152604080832061ffff8816808552908352928190205481518781529283015291929188917fe0922e7bbab538c684542e02d4f4f5a0e79649840567a4f0b754a4ca5451dba291015b60405180910390a45050505050565b6000805160206120a5833981519152610b05816116b3565b610b0d611431565b610b168561174f565b610b1f826119b3565b6001600160a01b0380851660009081526008602090815260408083209387168352929052205482811015610b6c57848184604051631dfaf61d60e21b81526004016108689392919061200c565b610b768382612043565b6001600160a01b038087166000818152600860209081526040808320948a16835293815283822094909455908152600990925281208054859290610bbb908490612043565b90915550506001600160a01b03808516908616877f1076aa399ac93d377478701fd266f1c5d2e948e1eb77ee5a5fe165c760231c4586610bfb8187612043565b6040805192835260208301919091520160405180910390a4505050505050565b6001600160a01b0381166000908152600c6020908152604080832054600a8352818420546009909352908320549091610c5391612056565b6106e99190612056565b6000805160206120a5833981519152610c75816116b3565b610c7d611431565b610c868661174f565b610c92868686866117bb565b610c9d8686846119d4565b505050505050565b6000805160206120a5833981519152610cbd816116b3565b610cc5611431565b610cce8561174f565b610cda858585856117bb565b5050505050565b6000805160206120a5833981519152610cf9816116b3565b610d01611431565b610d0a8461174f565b6108db8484846119d4565b7f65d7a28e3265b37a6474929f336521b332c1681b933f6cb9f3376673440d862a610d3f816116b3565b6109e2611b73565b600480546106fc90611fd2565b6000805160206120a5833981519152610d6c816116b3565b610d74611431565b610d7d8461174f565b610d86826119b3565b6001600160a01b0383166000908152600a602052604090205482811015610dc657838184604051631dfaf61d60e21b81526004016108689392919061200c565b610dd08382612043565b6001600160a01b0385166000818152600a6020526040902091909155857f70131c6e5f40ecfa2839efeeee2d404342f2d725fd9f46fdf6c1eb7b1a1336e185610e198186612043565b604080519283526020830191909152015b60405180910390a35050505050565b6000918252602082815260408084206001600160a01b0393909316845291905290205460ff1690565b600380546106fc90611fd2565b6000610e79611431565b610e84338484611457565b50600192915050565b6000805160206120a5833981519152610ea5816116b3565b610ead611431565b610eb68461174f565b610ec08383611976565b6001600160a01b0383166000908152600a602052604081208054849290610ee8908490612056565b90915550506001600160a01b0383166000818152600a60209081526040918290205482518681529182015286917f686e0ad46596b26cf49e665452aaaf503b824c3463b7350457027d31cd0b297f91015b60405180910390a350505050565b6000610f5282610c1b565b6001600160a01b0383166000908152600660205260409020546106e99190612043565b600082815260208190526040902060010154610f90816116b3565b6108db83836118b9565b6000805160206120a5833981519152610fb2816116b3565b610fba611431565b610fc38461174f565b610fcc83611bae565b610fd5826119b3565b8160056000828254610fe79190612056565b90915550506001600160a01b03831660009081526006602052604081208054849290611014908490612056565b909155505060405163a3bbd43960e01b81526001600160a01b0384811660048301528391600d916000917f00000000000000000000000000000000000000000000000000000000000000009091169063a3bbd43990602401602060405180830381865afa158015611089573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906110ad9190612069565b815260200190815260200160002060008282546110ca9190612056565b90915550506040518281526001600160a01b038416906000907fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef9060200160405180910390a36001600160a01b0383166000818152600660209081526040918290205482518681529182015286917ff720ec1616959b36c18456ab38551cd11b1af37e625ba3e9247de197322b1fbe9101610f39565b600061116b816116b3565b6001600160a01b0383166111925760405163d92e233d60e01b815260040160405180910390fd5b6001600160a01b0383166000818152600e6020526040808220859055518492917fe34b6d2e61b2d2c767692c6b156f14bf7c8ce033dea687128e043fa156e51d8d91a3505050565b6000805160206120a58339815191526111f2816116b3565b6111fa611431565b6112038561174f565b6001600160a01b03831661122a5760405163d92e233d60e01b815260040160405180910390fd5b6112348483611976565b6001600160a01b0380851660009081526008602090815260408083209387168352929052908120805484929061126b908490612056565b90915550506001600160a01b03841660009081526009602052604081208054849290611298908490612056565b90915550506001600160a01b038481166000818152600860209081526040808320948816808452948252918290205482518781529182015288917f5cea2999dd4b10517406aee065031ce3c53367043aaca691d25ece27df005cdc9101610ade565b611302611431565b336000908152600e60205260409020548015806113a8575060405163a3bbd43960e01b81526001600160a01b0385811660048301527f0000000000000000000000000000000000000000000000000000000000000000169063a3bbd43990602401602060405180830381865afa158015611380573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906113a49190612069565b8114155b156113d757604051632f6a436560e01b81523360048201526001600160a01b0385166024820152604401610868565b6113e08561174f565b6113eb848484611457565b826001600160a01b0316846001600160a01b0316867fe9afc0882f926b6f6a30ad89297aa3d4534cee03c8fe52b2fb642b569eaf025785604051610ade91815260200190565b60015460ff16156114555760405163d93c066560e01b815260040160405180910390fd5b565b816001600160a01b0316836001600160a01b031603611489576040516394a3d97960e01b815260040160405180910390fd5b61149283611bae565b61149b82611bae565b6114a58382611976565b6001600160a01b038316600090815260066020526040812080548392906114cd908490612043565b90915550506001600160a01b038216600090815260066020526040812080548392906114fa908490612056565b909155505060405163a3bbd43960e01b81526001600160a01b0384811660048301526000917f00000000000000000000000000000000000000000000000000000000000000009091169063a3bbd43990602401602060405180830381865afa15801561156a573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061158e9190612069565b60405163a3bbd43960e01b81526001600160a01b0385811660048301529192506000917f0000000000000000000000000000000000000000000000000000000000000000169063a3bbd43990602401602060405180830381865afa1580156115fa573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061161e9190612069565b905080821461166e576000828152600d602052604081208054859290611645908490612043565b90915550506000818152600d602052604081208054859290611668908490612056565b90915550505b836001600160a01b0316856001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef85604051610e2a91815260200190565b6109e28133611c60565b60006116c98383610e39565b611747576000838152602081815260408083206001600160a01b03861684529091529020805460ff191660011790556116ff3390565b6001600160a01b0316826001600160a01b0316847f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45060016106e9565b5060006106e9565b8061176d57604051636ed61f5160e11b815260040160405180910390fd5b6000818152600f602052604090205460ff16156117a05760405163167376a560e31b815260048101829052602401610868565b6000908152600f60205260409020805460ff19166001179055565b6117c4816119b3565b6001600160a01b0383166000908152600b6020908152604080832061ffff861684529091529020548181101561181357838183604051631dfaf61d60e21b81526004016108689392919061200c565b61181d8282612043565b6001600160a01b0385166000818152600b6020908152604080832061ffff89168452825280832094909455918152600c9091529081208054849290611863908490612043565b909155505061ffff83166001600160a01b038516867fab70b43d72ff2e91f05850c0ebf6294baab752f6d785cb3142e14d96980a30a4856118a48187612043565b60408051928352602083019190915201610ade565b60006118c58383610e39565b15611747576000838152602081815260408083206001600160a01b0386168085529252808320805460ff1916905551339286917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45060016106e9565b61192c611c9d565b6001805460ff191690557f5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa335b6040516001600160a01b03909116815260200160405180910390a1565b61197f816119b3565b600061198a83610f47565b9050818110156109ab5782818360405163126d048360e11b81526004016108689392919061200c565b806000036109e257604051631f2a200560e01b815260040160405180910390fd5b6119de8282611976565b6001600160a01b03821660009081526006602052604081208054839290611a06908490612043565b925050819055508060056000828254611a1f9190612043565b909155505060405163a3bbd43960e01b81526001600160a01b0383811660048301528291600d916000917f00000000000000000000000000000000000000000000000000000000000000009091169063a3bbd43990602401602060405180830381865afa158015611a94573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190611ab89190612069565b81526020019081526020016000206000828254611ad59190612043565b90915550506040518181526000906001600160a01b038416907fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef9060200160405180910390a36001600160a01b0382166000818152600660209081526040918290205482518581529182015285917f8dfe2e4992c35f0c2e1a1ae78bde2b832d7fabb19bb9e73ec22c5cc2ee89db23910160405180910390a3505050565b611b7b611431565b6001805460ff1916811790557f62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a25833611959565b60405163b9209e3360e01b81526001600160a01b0382811660048301527f0000000000000000000000000000000000000000000000000000000000000000169063b9209e3390602401602060405180830381865afa158015611c14573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190611c389190612082565b6109e25760405163b12c8f9160e01b81526001600160a01b0382166004820152602401610868565b611c6a8282610e39565b611c995760405163e2517d3f60e01b81526001600160a01b038216600482015260248101839052604401610868565b5050565b60015460ff1661145557604051638dfc202b60e01b815260040160405180910390fd5b600060208284031215611cd257600080fd5b81356001600160e01b031981168114611cea57600080fd5b9392505050565b602081526000825180602084015260005b81811015611d1f5760208186018101516040868401015201611d02565b506000604082850101526040601f19601f83011684010191505092915050565b80356001600160a01b0381168114611d5657600080fd5b919050565b60008060408385031215611d6e57600080fd5b611d7783611d3f565b946020939093013593505050565b600080600060608486031215611d9a57600080fd5b611da384611d3f565b9250611db160208501611d3f565b929592945050506040919091013590565b600060208284031215611dd457600080fd5b5035919050565b600060208284031215611ded57600080fd5b611cea82611d3f565b60008060408385031215611e0957600080fd5b82359150611e1960208401611d3f565b90509250929050565b803561ffff81168114611d5657600080fd5b60008060008060008060c08789031215611e4d57600080fd5b86359550611e5d60208801611d3f565b9450611e6b60408801611d3f565b9350611e7960608801611e22565b9598949750929560808101359460a0909101359350915050565b60008060008060808587031215611ea957600080fd5b84359350611eb960208601611d3f565b9250611ec760408601611e22565b9396929550929360600135925050565b60008060008060808587031215611eed57600080fd5b84359350611efd60208601611d3f565b9250611ec760408601611d3f565b600080600080600060a08688031215611f2357600080fd5b85359450611f3360208701611d3f565b9350611f4160408701611e22565b94979396509394606081013594506080013592915050565b600080600060608486031215611f6e57600080fd5b83359250611db160208501611d3f565b60008060408385031215611f9157600080fd5b611f9a83611d3f565b9150611e1960208401611e22565b60008060408385031215611fbb57600080fd5b611fc483611d3f565b9150611e1960208401611d3f565b600181811c90821680611fe657607f821691505b60208210810361200657634e487b7160e01b600052602260045260246000fd5b50919050565b6001600160a01b039390931683526020830191909152604082015260600190565b634e487b7160e01b600052601160045260246000fd5b818103818111156106e9576106e961202d565b808201808211156106e9576106e961202d565b60006020828403121561207b57600080fd5b5051919050565b60006020828403121561209457600080fd5b81518015158114611cea57600080fdfeedcc084d3dcd65a1f7f23c65c46722faca6953d28e43150a467cf43e5c309238a2646970667358221220a117c72901d96caace435a19e6146b14cf7f7d63c98a990a2f1a1d643d48686664736f6c634300081c0033",
}

// SecurityTokenABI is the input ABI used to generate the binding from.
// Deprecated: Use SecurityTokenMetaData.ABI instead.
var SecurityTokenABI = SecurityTokenMetaData.ABI

// SecurityTokenBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use SecurityTokenMetaData.Bin instead.
var SecurityTokenBin = SecurityTokenMetaData.Bin

// DeploySecurityToken deploys a new Ethereum contract, binding an instance of SecurityToken to it.
func DeploySecurityToken(auth *bind.TransactOpts, backend bind.ContractBackend, name_ string, symbol_ string, securityCode_ string, registry common.Address, admin common.Address) (common.Address, *types.Transaction, *SecurityToken, error) {
	parsed, err := SecurityTokenMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(SecurityTokenBin), backend, name_, symbol_, securityCode_, registry, admin)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &SecurityToken{SecurityTokenCaller: SecurityTokenCaller{contract: contract}, SecurityTokenTransactor: SecurityTokenTransactor{contract: contract}, SecurityTokenFilterer: SecurityTokenFilterer{contract: contract}}, nil
}

// SecurityToken is an auto generated Go binding around an Ethereum contract.
type SecurityToken struct {
	SecurityTokenCaller     // Read-only binding to the contract
	SecurityTokenTransactor // Write-only binding to the contract
	SecurityTokenFilterer   // Log filterer for contract events
}

// SecurityTokenCaller is an auto generated read-only Go binding around an Ethereum contract.
type SecurityTokenCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SecurityTokenTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SecurityTokenTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SecurityTokenFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SecurityTokenFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SecurityTokenSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SecurityTokenSession struct {
	Contract     *SecurityToken    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SecurityTokenCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SecurityTokenCallerSession struct {
	Contract *SecurityTokenCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// SecurityTokenTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SecurityTokenTransactorSession struct {
	Contract     *SecurityTokenTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// SecurityTokenRaw is an auto generated low-level Go binding around an Ethereum contract.
type SecurityTokenRaw struct {
	Contract *SecurityToken // Generic contract binding to access the raw methods on
}

// SecurityTokenCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SecurityTokenCallerRaw struct {
	Contract *SecurityTokenCaller // Generic read-only contract binding to access the raw methods on
}

// SecurityTokenTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SecurityTokenTransactorRaw struct {
	Contract *SecurityTokenTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSecurityToken creates a new instance of SecurityToken, bound to a specific deployed contract.
func NewSecurityToken(address common.Address, backend bind.ContractBackend) (*SecurityToken, error) {
	contract, err := bindSecurityToken(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SecurityToken{SecurityTokenCaller: SecurityTokenCaller{contract: contract}, SecurityTokenTransactor: SecurityTokenTransactor{contract: contract}, SecurityTokenFilterer: SecurityTokenFilterer{contract: contract}}, nil
}

// NewSecurityTokenCaller creates a new read-only instance of SecurityToken, bound to a specific deployed contract.
func NewSecurityTokenCaller(address common.Address, caller bind.ContractCaller) (*SecurityTokenCaller, error) {
	contract, err := bindSecurityToken(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenCaller{contract: contract}, nil
}

// NewSecurityTokenTransactor creates a new write-only instance of SecurityToken, bound to a specific deployed contract.
func NewSecurityTokenTransactor(address common.Address, transactor bind.ContractTransactor) (*SecurityTokenTransactor, error) {
	contract, err := bindSecurityToken(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenTransactor{contract: contract}, nil
}

// NewSecurityTokenFilterer creates a new log filterer instance of SecurityToken, bound to a specific deployed contract.
func NewSecurityTokenFilterer(address common.Address, filterer bind.ContractFilterer) (*SecurityTokenFilterer, error) {
	contract, err := bindSecurityToken(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenFilterer{contract: contract}, nil
}

// bindSecurityToken binds a generic wrapper to an already deployed contract.
func bindSecurityToken(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SecurityTokenMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SecurityToken *SecurityTokenRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SecurityToken.Contract.SecurityTokenCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SecurityToken *SecurityTokenRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SecurityToken.Contract.SecurityTokenTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SecurityToken *SecurityTokenRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SecurityToken.Contract.SecurityTokenTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SecurityToken *SecurityTokenCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SecurityToken.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SecurityToken *SecurityTokenTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SecurityToken.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SecurityToken *SecurityTokenTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SecurityToken.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_SecurityToken *SecurityTokenCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_SecurityToken *SecurityTokenSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _SecurityToken.Contract.DEFAULTADMINROLE(&_SecurityToken.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_SecurityToken *SecurityTokenCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _SecurityToken.Contract.DEFAULTADMINROLE(&_SecurityToken.CallOpts)
}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_SecurityToken *SecurityTokenCaller) PAUSERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "PAUSER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_SecurityToken *SecurityTokenSession) PAUSERROLE() ([32]byte, error) {
	return _SecurityToken.Contract.PAUSERROLE(&_SecurityToken.CallOpts)
}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_SecurityToken *SecurityTokenCallerSession) PAUSERROLE() ([32]byte, error) {
	return _SecurityToken.Contract.PAUSERROLE(&_SecurityToken.CallOpts)
}

// REGISTRARROLE is a free data retrieval call binding the contract method 0xf68e9553.
//
// Solidity: function REGISTRAR_ROLE() view returns(bytes32)
func (_SecurityToken *SecurityTokenCaller) REGISTRARROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "REGISTRAR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// REGISTRARROLE is a free data retrieval call binding the contract method 0xf68e9553.
//
// Solidity: function REGISTRAR_ROLE() view returns(bytes32)
func (_SecurityToken *SecurityTokenSession) REGISTRARROLE() ([32]byte, error) {
	return _SecurityToken.Contract.REGISTRARROLE(&_SecurityToken.CallOpts)
}

// REGISTRARROLE is a free data retrieval call binding the contract method 0xf68e9553.
//
// Solidity: function REGISTRAR_ROLE() view returns(bytes32)
func (_SecurityToken *SecurityTokenCallerSession) REGISTRARROLE() ([32]byte, error) {
	return _SecurityToken.Contract.REGISTRARROLE(&_SecurityToken.CallOpts)
}

// AgentInstitution is a free data retrieval call binding the contract method 0xa5775f66.
//
// Solidity: function agentInstitution(address agent) view returns(bytes32 institution)
func (_SecurityToken *SecurityTokenCaller) AgentInstitution(opts *bind.CallOpts, agent common.Address) ([32]byte, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "agentInstitution", agent)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// AgentInstitution is a free data retrieval call binding the contract method 0xa5775f66.
//
// Solidity: function agentInstitution(address agent) view returns(bytes32 institution)
func (_SecurityToken *SecurityTokenSession) AgentInstitution(agent common.Address) ([32]byte, error) {
	return _SecurityToken.Contract.AgentInstitution(&_SecurityToken.CallOpts, agent)
}

// AgentInstitution is a free data retrieval call binding the contract method 0xa5775f66.
//
// Solidity: function agentInstitution(address agent) view returns(bytes32 institution)
func (_SecurityToken *SecurityTokenCallerSession) AgentInstitution(agent common.Address) ([32]byte, error) {
	return _SecurityToken.Contract.AgentInstitution(&_SecurityToken.CallOpts, agent)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address holder, address spender) view returns(uint256)
func (_SecurityToken *SecurityTokenCaller) Allowance(opts *bind.CallOpts, holder common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "allowance", holder, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address holder, address spender) view returns(uint256)
func (_SecurityToken *SecurityTokenSession) Allowance(holder common.Address, spender common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.Allowance(&_SecurityToken.CallOpts, holder, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address holder, address spender) view returns(uint256)
func (_SecurityToken *SecurityTokenCallerSession) Allowance(holder common.Address, spender common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.Allowance(&_SecurityToken.CallOpts, holder, spender)
}

// AvailableOf is a free data retrieval call binding the contract method 0xd546da90.
//
// Solidity: function availableOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenCaller) AvailableOf(opts *bind.CallOpts, holder common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "availableOf", holder)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AvailableOf is a free data retrieval call binding the contract method 0xd546da90.
//
// Solidity: function availableOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenSession) AvailableOf(holder common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.AvailableOf(&_SecurityToken.CallOpts, holder)
}

// AvailableOf is a free data retrieval call binding the contract method 0xd546da90.
//
// Solidity: function availableOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenCallerSession) AvailableOf(holder common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.AvailableOf(&_SecurityToken.CallOpts, holder)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenCaller) BalanceOf(opts *bind.CallOpts, holder common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "balanceOf", holder)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenSession) BalanceOf(holder common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.BalanceOf(&_SecurityToken.CallOpts, holder)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenCallerSession) BalanceOf(holder common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.BalanceOf(&_SecurityToken.CallOpts, holder)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SecurityToken *SecurityTokenCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SecurityToken *SecurityTokenSession) Decimals() (uint8, error) {
	return _SecurityToken.Contract.Decimals(&_SecurityToken.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_SecurityToken *SecurityTokenCallerSession) Decimals() (uint8, error) {
	return _SecurityToken.Contract.Decimals(&_SecurityToken.CallOpts)
}

// EncumberedOf is a free data retrieval call binding the contract method 0x46ce44f0.
//
// Solidity: function encumberedOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenCaller) EncumberedOf(opts *bind.CallOpts, holder common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "encumberedOf", holder)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EncumberedOf is a free data retrieval call binding the contract method 0x46ce44f0.
//
// Solidity: function encumberedOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenSession) EncumberedOf(holder common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.EncumberedOf(&_SecurityToken.CallOpts, holder)
}

// EncumberedOf is a free data retrieval call binding the contract method 0x46ce44f0.
//
// Solidity: function encumberedOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenCallerSession) EncumberedOf(holder common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.EncumberedOf(&_SecurityToken.CallOpts, holder)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_SecurityToken *SecurityTokenCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_SecurityToken *SecurityTokenSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _SecurityToken.Contract.GetRoleAdmin(&_SecurityToken.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_SecurityToken *SecurityTokenCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _SecurityToken.Contract.GetRoleAdmin(&_SecurityToken.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_SecurityToken *SecurityTokenCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_SecurityToken *SecurityTokenSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _SecurityToken.Contract.HasRole(&_SecurityToken.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_SecurityToken *SecurityTokenCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _SecurityToken.Contract.HasRole(&_SecurityToken.CallOpts, role, account)
}

// IdentityRegistry is a free data retrieval call binding the contract method 0x134e18f4.
//
// Solidity: function identityRegistry() view returns(address)
func (_SecurityToken *SecurityTokenCaller) IdentityRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "identityRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// IdentityRegistry is a free data retrieval call binding the contract method 0x134e18f4.
//
// Solidity: function identityRegistry() view returns(address)
func (_SecurityToken *SecurityTokenSession) IdentityRegistry() (common.Address, error) {
	return _SecurityToken.Contract.IdentityRegistry(&_SecurityToken.CallOpts)
}

// IdentityRegistry is a free data retrieval call binding the contract method 0x134e18f4.
//
// Solidity: function identityRegistry() view returns(address)
func (_SecurityToken *SecurityTokenCallerSession) IdentityRegistry() (common.Address, error) {
	return _SecurityToken.Contract.IdentityRegistry(&_SecurityToken.CallOpts)
}

// InstitutionBalance is a free data retrieval call binding the contract method 0x8584212d.
//
// Solidity: function institutionBalance(bytes32 institution) view returns(uint256)
func (_SecurityToken *SecurityTokenCaller) InstitutionBalance(opts *bind.CallOpts, institution [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "institutionBalance", institution)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// InstitutionBalance is a free data retrieval call binding the contract method 0x8584212d.
//
// Solidity: function institutionBalance(bytes32 institution) view returns(uint256)
func (_SecurityToken *SecurityTokenSession) InstitutionBalance(institution [32]byte) (*big.Int, error) {
	return _SecurityToken.Contract.InstitutionBalance(&_SecurityToken.CallOpts, institution)
}

// InstitutionBalance is a free data retrieval call binding the contract method 0x8584212d.
//
// Solidity: function institutionBalance(bytes32 institution) view returns(uint256)
func (_SecurityToken *SecurityTokenCallerSession) InstitutionBalance(institution [32]byte) (*big.Int, error) {
	return _SecurityToken.Contract.InstitutionBalance(&_SecurityToken.CallOpts, institution)
}

// InstructionUsed is a free data retrieval call binding the contract method 0xbd36927f.
//
// Solidity: function instructionUsed(bytes32 instructionId) view returns(bool)
func (_SecurityToken *SecurityTokenCaller) InstructionUsed(opts *bind.CallOpts, instructionId [32]byte) (bool, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "instructionUsed", instructionId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// InstructionUsed is a free data retrieval call binding the contract method 0xbd36927f.
//
// Solidity: function instructionUsed(bytes32 instructionId) view returns(bool)
func (_SecurityToken *SecurityTokenSession) InstructionUsed(instructionId [32]byte) (bool, error) {
	return _SecurityToken.Contract.InstructionUsed(&_SecurityToken.CallOpts, instructionId)
}

// InstructionUsed is a free data retrieval call binding the contract method 0xbd36927f.
//
// Solidity: function instructionUsed(bytes32 instructionId) view returns(bool)
func (_SecurityToken *SecurityTokenCallerSession) InstructionUsed(instructionId [32]byte) (bool, error) {
	return _SecurityToken.Contract.InstructionUsed(&_SecurityToken.CallOpts, instructionId)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SecurityToken *SecurityTokenCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SecurityToken *SecurityTokenSession) Name() (string, error) {
	return _SecurityToken.Contract.Name(&_SecurityToken.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_SecurityToken *SecurityTokenCallerSession) Name() (string, error) {
	return _SecurityToken.Contract.Name(&_SecurityToken.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SecurityToken *SecurityTokenCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SecurityToken *SecurityTokenSession) Paused() (bool, error) {
	return _SecurityToken.Contract.Paused(&_SecurityToken.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SecurityToken *SecurityTokenCallerSession) Paused() (bool, error) {
	return _SecurityToken.Contract.Paused(&_SecurityToken.CallOpts)
}

// PledgedOf is a free data retrieval call binding the contract method 0xe1baef83.
//
// Solidity: function pledgedOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenCaller) PledgedOf(opts *bind.CallOpts, holder common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "pledgedOf", holder)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PledgedOf is a free data retrieval call binding the contract method 0xe1baef83.
//
// Solidity: function pledgedOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenSession) PledgedOf(holder common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.PledgedOf(&_SecurityToken.CallOpts, holder)
}

// PledgedOf is a free data retrieval call binding the contract method 0xe1baef83.
//
// Solidity: function pledgedOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenCallerSession) PledgedOf(holder common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.PledgedOf(&_SecurityToken.CallOpts, holder)
}

// PledgedTo is a free data retrieval call binding the contract method 0x971fc87b.
//
// Solidity: function pledgedTo(address holder, address pledgee) view returns(uint256)
func (_SecurityToken *SecurityTokenCaller) PledgedTo(opts *bind.CallOpts, holder common.Address, pledgee common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "pledgedTo", holder, pledgee)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PledgedTo is a free data retrieval call binding the contract method 0x971fc87b.
//
// Solidity: function pledgedTo(address holder, address pledgee) view returns(uint256)
func (_SecurityToken *SecurityTokenSession) PledgedTo(holder common.Address, pledgee common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.PledgedTo(&_SecurityToken.CallOpts, holder, pledgee)
}

// PledgedTo is a free data retrieval call binding the contract method 0x971fc87b.
//
// Solidity: function pledgedTo(address holder, address pledgee) view returns(uint256)
func (_SecurityToken *SecurityTokenCallerSession) PledgedTo(holder common.Address, pledgee common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.PledgedTo(&_SecurityToken.CallOpts, holder, pledgee)
}

// RestrictedOf is a free data retrieval call binding the contract method 0x81771b1d.
//
// Solidity: function restrictedOf(address holder, uint16 reason) view returns(uint256)
func (_SecurityToken *SecurityTokenCaller) RestrictedOf(opts *bind.CallOpts, holder common.Address, reason uint16) (*big.Int, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "restrictedOf", holder, reason)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RestrictedOf is a free data retrieval call binding the contract method 0x81771b1d.
//
// Solidity: function restrictedOf(address holder, uint16 reason) view returns(uint256)
func (_SecurityToken *SecurityTokenSession) RestrictedOf(holder common.Address, reason uint16) (*big.Int, error) {
	return _SecurityToken.Contract.RestrictedOf(&_SecurityToken.CallOpts, holder, reason)
}

// RestrictedOf is a free data retrieval call binding the contract method 0x81771b1d.
//
// Solidity: function restrictedOf(address holder, uint16 reason) view returns(uint256)
func (_SecurityToken *SecurityTokenCallerSession) RestrictedOf(holder common.Address, reason uint16) (*big.Int, error) {
	return _SecurityToken.Contract.RestrictedOf(&_SecurityToken.CallOpts, holder, reason)
}

// RestrictedTotalOf is a free data retrieval call binding the contract method 0xffeacc34.
//
// Solidity: function restrictedTotalOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenCaller) RestrictedTotalOf(opts *bind.CallOpts, holder common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "restrictedTotalOf", holder)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RestrictedTotalOf is a free data retrieval call binding the contract method 0xffeacc34.
//
// Solidity: function restrictedTotalOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenSession) RestrictedTotalOf(holder common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.RestrictedTotalOf(&_SecurityToken.CallOpts, holder)
}

// RestrictedTotalOf is a free data retrieval call binding the contract method 0xffeacc34.
//
// Solidity: function restrictedTotalOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenCallerSession) RestrictedTotalOf(holder common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.RestrictedTotalOf(&_SecurityToken.CallOpts, holder)
}

// SecurityCode is a free data retrieval call binding the contract method 0x8a172ca5.
//
// Solidity: function securityCode() view returns(string)
func (_SecurityToken *SecurityTokenCaller) SecurityCode(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "securityCode")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// SecurityCode is a free data retrieval call binding the contract method 0x8a172ca5.
//
// Solidity: function securityCode() view returns(string)
func (_SecurityToken *SecurityTokenSession) SecurityCode() (string, error) {
	return _SecurityToken.Contract.SecurityCode(&_SecurityToken.CallOpts)
}

// SecurityCode is a free data retrieval call binding the contract method 0x8a172ca5.
//
// Solidity: function securityCode() view returns(string)
func (_SecurityToken *SecurityTokenCallerSession) SecurityCode() (string, error) {
	return _SecurityToken.Contract.SecurityCode(&_SecurityToken.CallOpts)
}

// SeizedOf is a free data retrieval call binding the contract method 0x2c4d187b.
//
// Solidity: function seizedOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenCaller) SeizedOf(opts *bind.CallOpts, holder common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "seizedOf", holder)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SeizedOf is a free data retrieval call binding the contract method 0x2c4d187b.
//
// Solidity: function seizedOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenSession) SeizedOf(holder common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.SeizedOf(&_SecurityToken.CallOpts, holder)
}

// SeizedOf is a free data retrieval call binding the contract method 0x2c4d187b.
//
// Solidity: function seizedOf(address holder) view returns(uint256)
func (_SecurityToken *SecurityTokenCallerSession) SeizedOf(holder common.Address) (*big.Int, error) {
	return _SecurityToken.Contract.SeizedOf(&_SecurityToken.CallOpts, holder)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_SecurityToken *SecurityTokenCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_SecurityToken *SecurityTokenSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _SecurityToken.Contract.SupportsInterface(&_SecurityToken.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_SecurityToken *SecurityTokenCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _SecurityToken.Contract.SupportsInterface(&_SecurityToken.CallOpts, interfaceId)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SecurityToken *SecurityTokenCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SecurityToken *SecurityTokenSession) Symbol() (string, error) {
	return _SecurityToken.Contract.Symbol(&_SecurityToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_SecurityToken *SecurityTokenCallerSession) Symbol() (string, error) {
	return _SecurityToken.Contract.Symbol(&_SecurityToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SecurityToken *SecurityTokenCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SecurityToken.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SecurityToken *SecurityTokenSession) TotalSupply() (*big.Int, error) {
	return _SecurityToken.Contract.TotalSupply(&_SecurityToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_SecurityToken *SecurityTokenCallerSession) TotalSupply() (*big.Int, error) {
	return _SecurityToken.Contract.TotalSupply(&_SecurityToken.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_SecurityToken *SecurityTokenTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_SecurityToken *SecurityTokenSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Approve(&_SecurityToken.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_SecurityToken *SecurityTokenTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Approve(&_SecurityToken.TransactOpts, spender, amount)
}

// BookTransfer is a paid mutator transaction binding the contract method 0xf02445bb.
//
// Solidity: function bookTransfer(bytes32 instructionId, address from, address to, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactor) BookTransfer(opts *bind.TransactOpts, instructionId [32]byte, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "bookTransfer", instructionId, from, to, amount)
}

// BookTransfer is a paid mutator transaction binding the contract method 0xf02445bb.
//
// Solidity: function bookTransfer(bytes32 instructionId, address from, address to, uint256 amount) returns()
func (_SecurityToken *SecurityTokenSession) BookTransfer(instructionId [32]byte, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.BookTransfer(&_SecurityToken.TransactOpts, instructionId, from, to, amount)
}

// BookTransfer is a paid mutator transaction binding the contract method 0xf02445bb.
//
// Solidity: function bookTransfer(bytes32 instructionId, address from, address to, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactorSession) BookTransfer(instructionId [32]byte, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.BookTransfer(&_SecurityToken.TransactOpts, instructionId, from, to, amount)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_SecurityToken *SecurityTokenTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_SecurityToken *SecurityTokenSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _SecurityToken.Contract.GrantRole(&_SecurityToken.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_SecurityToken *SecurityTokenTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _SecurityToken.Contract.GrantRole(&_SecurityToken.TransactOpts, role, account)
}

// Issue is a paid mutator transaction binding the contract method 0xe16447c7.
//
// Solidity: function issue(bytes32 instructionId, address to, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactor) Issue(opts *bind.TransactOpts, instructionId [32]byte, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "issue", instructionId, to, amount)
}

// Issue is a paid mutator transaction binding the contract method 0xe16447c7.
//
// Solidity: function issue(bytes32 instructionId, address to, uint256 amount) returns()
func (_SecurityToken *SecurityTokenSession) Issue(instructionId [32]byte, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Issue(&_SecurityToken.TransactOpts, instructionId, to, amount)
}

// Issue is a paid mutator transaction binding the contract method 0xe16447c7.
//
// Solidity: function issue(bytes32 instructionId, address to, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactorSession) Issue(instructionId [32]byte, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Issue(&_SecurityToken.TransactOpts, instructionId, to, amount)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_SecurityToken *SecurityTokenTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_SecurityToken *SecurityTokenSession) Pause() (*types.Transaction, error) {
	return _SecurityToken.Contract.Pause(&_SecurityToken.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_SecurityToken *SecurityTokenTransactorSession) Pause() (*types.Transaction, error) {
	return _SecurityToken.Contract.Pause(&_SecurityToken.TransactOpts)
}

// Pledge is a paid mutator transaction binding the contract method 0xe8ccab42.
//
// Solidity: function pledge(bytes32 instructionId, address holder, address pledgee, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactor) Pledge(opts *bind.TransactOpts, instructionId [32]byte, holder common.Address, pledgee common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "pledge", instructionId, holder, pledgee, amount)
}

// Pledge is a paid mutator transaction binding the contract method 0xe8ccab42.
//
// Solidity: function pledge(bytes32 instructionId, address holder, address pledgee, uint256 amount) returns()
func (_SecurityToken *SecurityTokenSession) Pledge(instructionId [32]byte, holder common.Address, pledgee common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Pledge(&_SecurityToken.TransactOpts, instructionId, holder, pledgee, amount)
}

// Pledge is a paid mutator transaction binding the contract method 0xe8ccab42.
//
// Solidity: function pledge(bytes32 instructionId, address holder, address pledgee, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactorSession) Pledge(instructionId [32]byte, holder common.Address, pledgee common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Pledge(&_SecurityToken.TransactOpts, instructionId, holder, pledgee, amount)
}

// Redeem is a paid mutator transaction binding the contract method 0x7f85e9e7.
//
// Solidity: function redeem(bytes32 instructionId, address from, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactor) Redeem(opts *bind.TransactOpts, instructionId [32]byte, from common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "redeem", instructionId, from, amount)
}

// Redeem is a paid mutator transaction binding the contract method 0x7f85e9e7.
//
// Solidity: function redeem(bytes32 instructionId, address from, uint256 amount) returns()
func (_SecurityToken *SecurityTokenSession) Redeem(instructionId [32]byte, from common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Redeem(&_SecurityToken.TransactOpts, instructionId, from, amount)
}

// Redeem is a paid mutator transaction binding the contract method 0x7f85e9e7.
//
// Solidity: function redeem(bytes32 instructionId, address from, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactorSession) Redeem(instructionId [32]byte, from common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Redeem(&_SecurityToken.TransactOpts, instructionId, from, amount)
}

// ReleaseAndRedeem is a paid mutator transaction binding the contract method 0x50b5ab98.
//
// Solidity: function releaseAndRedeem(bytes32 instructionId, address from, uint16 reason, uint256 releaseAmount, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactor) ReleaseAndRedeem(opts *bind.TransactOpts, instructionId [32]byte, from common.Address, reason uint16, releaseAmount *big.Int, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "releaseAndRedeem", instructionId, from, reason, releaseAmount, amount)
}

// ReleaseAndRedeem is a paid mutator transaction binding the contract method 0x50b5ab98.
//
// Solidity: function releaseAndRedeem(bytes32 instructionId, address from, uint16 reason, uint256 releaseAmount, uint256 amount) returns()
func (_SecurityToken *SecurityTokenSession) ReleaseAndRedeem(instructionId [32]byte, from common.Address, reason uint16, releaseAmount *big.Int, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.ReleaseAndRedeem(&_SecurityToken.TransactOpts, instructionId, from, reason, releaseAmount, amount)
}

// ReleaseAndRedeem is a paid mutator transaction binding the contract method 0x50b5ab98.
//
// Solidity: function releaseAndRedeem(bytes32 instructionId, address from, uint16 reason, uint256 releaseAmount, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactorSession) ReleaseAndRedeem(instructionId [32]byte, from common.Address, reason uint16, releaseAmount *big.Int, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.ReleaseAndRedeem(&_SecurityToken.TransactOpts, instructionId, from, reason, releaseAmount, amount)
}

// ReleaseAndTransfer is a paid mutator transaction binding the contract method 0x32cf0b80.
//
// Solidity: function releaseAndTransfer(bytes32 instructionId, address from, address to, uint16 reason, uint256 releaseAmount, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactor) ReleaseAndTransfer(opts *bind.TransactOpts, instructionId [32]byte, from common.Address, to common.Address, reason uint16, releaseAmount *big.Int, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "releaseAndTransfer", instructionId, from, to, reason, releaseAmount, amount)
}

// ReleaseAndTransfer is a paid mutator transaction binding the contract method 0x32cf0b80.
//
// Solidity: function releaseAndTransfer(bytes32 instructionId, address from, address to, uint16 reason, uint256 releaseAmount, uint256 amount) returns()
func (_SecurityToken *SecurityTokenSession) ReleaseAndTransfer(instructionId [32]byte, from common.Address, to common.Address, reason uint16, releaseAmount *big.Int, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.ReleaseAndTransfer(&_SecurityToken.TransactOpts, instructionId, from, to, reason, releaseAmount, amount)
}

// ReleaseAndTransfer is a paid mutator transaction binding the contract method 0x32cf0b80.
//
// Solidity: function releaseAndTransfer(bytes32 instructionId, address from, address to, uint16 reason, uint256 releaseAmount, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactorSession) ReleaseAndTransfer(instructionId [32]byte, from common.Address, to common.Address, reason uint16, releaseAmount *big.Int, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.ReleaseAndTransfer(&_SecurityToken.TransactOpts, instructionId, from, to, reason, releaseAmount, amount)
}

// ReleasePledge is a paid mutator transaction binding the contract method 0x455c9e0c.
//
// Solidity: function releasePledge(bytes32 instructionId, address holder, address pledgee, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactor) ReleasePledge(opts *bind.TransactOpts, instructionId [32]byte, holder common.Address, pledgee common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "releasePledge", instructionId, holder, pledgee, amount)
}

// ReleasePledge is a paid mutator transaction binding the contract method 0x455c9e0c.
//
// Solidity: function releasePledge(bytes32 instructionId, address holder, address pledgee, uint256 amount) returns()
func (_SecurityToken *SecurityTokenSession) ReleasePledge(instructionId [32]byte, holder common.Address, pledgee common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.ReleasePledge(&_SecurityToken.TransactOpts, instructionId, holder, pledgee, amount)
}

// ReleasePledge is a paid mutator transaction binding the contract method 0x455c9e0c.
//
// Solidity: function releasePledge(bytes32 instructionId, address holder, address pledgee, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactorSession) ReleasePledge(instructionId [32]byte, holder common.Address, pledgee common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.ReleasePledge(&_SecurityToken.TransactOpts, instructionId, holder, pledgee, amount)
}

// ReleaseRestriction is a paid mutator transaction binding the contract method 0x75d14cfe.
//
// Solidity: function releaseRestriction(bytes32 instructionId, address holder, uint16 reason, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactor) ReleaseRestriction(opts *bind.TransactOpts, instructionId [32]byte, holder common.Address, reason uint16, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "releaseRestriction", instructionId, holder, reason, amount)
}

// ReleaseRestriction is a paid mutator transaction binding the contract method 0x75d14cfe.
//
// Solidity: function releaseRestriction(bytes32 instructionId, address holder, uint16 reason, uint256 amount) returns()
func (_SecurityToken *SecurityTokenSession) ReleaseRestriction(instructionId [32]byte, holder common.Address, reason uint16, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.ReleaseRestriction(&_SecurityToken.TransactOpts, instructionId, holder, reason, amount)
}

// ReleaseRestriction is a paid mutator transaction binding the contract method 0x75d14cfe.
//
// Solidity: function releaseRestriction(bytes32 instructionId, address holder, uint16 reason, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactorSession) ReleaseRestriction(instructionId [32]byte, holder common.Address, reason uint16, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.ReleaseRestriction(&_SecurityToken.TransactOpts, instructionId, holder, reason, amount)
}

// ReleaseSeizure is a paid mutator transaction binding the contract method 0x90e28cec.
//
// Solidity: function releaseSeizure(bytes32 instructionId, address holder, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactor) ReleaseSeizure(opts *bind.TransactOpts, instructionId [32]byte, holder common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "releaseSeizure", instructionId, holder, amount)
}

// ReleaseSeizure is a paid mutator transaction binding the contract method 0x90e28cec.
//
// Solidity: function releaseSeizure(bytes32 instructionId, address holder, uint256 amount) returns()
func (_SecurityToken *SecurityTokenSession) ReleaseSeizure(instructionId [32]byte, holder common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.ReleaseSeizure(&_SecurityToken.TransactOpts, instructionId, holder, amount)
}

// ReleaseSeizure is a paid mutator transaction binding the contract method 0x90e28cec.
//
// Solidity: function releaseSeizure(bytes32 instructionId, address holder, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactorSession) ReleaseSeizure(instructionId [32]byte, holder common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.ReleaseSeizure(&_SecurityToken.TransactOpts, instructionId, holder, amount)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_SecurityToken *SecurityTokenTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_SecurityToken *SecurityTokenSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _SecurityToken.Contract.RenounceRole(&_SecurityToken.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_SecurityToken *SecurityTokenTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _SecurityToken.Contract.RenounceRole(&_SecurityToken.TransactOpts, role, callerConfirmation)
}

// Restrict is a paid mutator transaction binding the contract method 0x42a9d1f8.
//
// Solidity: function restrict(bytes32 instructionId, address holder, uint16 reason, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactor) Restrict(opts *bind.TransactOpts, instructionId [32]byte, holder common.Address, reason uint16, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "restrict", instructionId, holder, reason, amount)
}

// Restrict is a paid mutator transaction binding the contract method 0x42a9d1f8.
//
// Solidity: function restrict(bytes32 instructionId, address holder, uint16 reason, uint256 amount) returns()
func (_SecurityToken *SecurityTokenSession) Restrict(instructionId [32]byte, holder common.Address, reason uint16, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Restrict(&_SecurityToken.TransactOpts, instructionId, holder, reason, amount)
}

// Restrict is a paid mutator transaction binding the contract method 0x42a9d1f8.
//
// Solidity: function restrict(bytes32 instructionId, address holder, uint16 reason, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactorSession) Restrict(instructionId [32]byte, holder common.Address, reason uint16, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Restrict(&_SecurityToken.TransactOpts, instructionId, holder, reason, amount)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_SecurityToken *SecurityTokenTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_SecurityToken *SecurityTokenSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _SecurityToken.Contract.RevokeRole(&_SecurityToken.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_SecurityToken *SecurityTokenTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _SecurityToken.Contract.RevokeRole(&_SecurityToken.TransactOpts, role, account)
}

// Seize is a paid mutator transaction binding the contract method 0xcc725158.
//
// Solidity: function seize(bytes32 instructionId, address holder, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactor) Seize(opts *bind.TransactOpts, instructionId [32]byte, holder common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "seize", instructionId, holder, amount)
}

// Seize is a paid mutator transaction binding the contract method 0xcc725158.
//
// Solidity: function seize(bytes32 instructionId, address holder, uint256 amount) returns()
func (_SecurityToken *SecurityTokenSession) Seize(instructionId [32]byte, holder common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Seize(&_SecurityToken.TransactOpts, instructionId, holder, amount)
}

// Seize is a paid mutator transaction binding the contract method 0xcc725158.
//
// Solidity: function seize(bytes32 instructionId, address holder, uint256 amount) returns()
func (_SecurityToken *SecurityTokenTransactorSession) Seize(instructionId [32]byte, holder common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Seize(&_SecurityToken.TransactOpts, instructionId, holder, amount)
}

// SetAgent is a paid mutator transaction binding the contract method 0xe177c251.
//
// Solidity: function setAgent(address agent, bytes32 institution) returns()
func (_SecurityToken *SecurityTokenTransactor) SetAgent(opts *bind.TransactOpts, agent common.Address, institution [32]byte) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "setAgent", agent, institution)
}

// SetAgent is a paid mutator transaction binding the contract method 0xe177c251.
//
// Solidity: function setAgent(address agent, bytes32 institution) returns()
func (_SecurityToken *SecurityTokenSession) SetAgent(agent common.Address, institution [32]byte) (*types.Transaction, error) {
	return _SecurityToken.Contract.SetAgent(&_SecurityToken.TransactOpts, agent, institution)
}

// SetAgent is a paid mutator transaction binding the contract method 0xe177c251.
//
// Solidity: function setAgent(address agent, bytes32 institution) returns()
func (_SecurityToken *SecurityTokenTransactorSession) SetAgent(agent common.Address, institution [32]byte) (*types.Transaction, error) {
	return _SecurityToken.Contract.SetAgent(&_SecurityToken.TransactOpts, agent, institution)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_SecurityToken *SecurityTokenTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_SecurityToken *SecurityTokenSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Transfer(&_SecurityToken.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_SecurityToken *SecurityTokenTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.Transfer(&_SecurityToken.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_SecurityToken *SecurityTokenTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_SecurityToken *SecurityTokenSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.TransferFrom(&_SecurityToken.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_SecurityToken *SecurityTokenTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SecurityToken.Contract.TransferFrom(&_SecurityToken.TransactOpts, from, to, amount)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_SecurityToken *SecurityTokenTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SecurityToken.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_SecurityToken *SecurityTokenSession) Unpause() (*types.Transaction, error) {
	return _SecurityToken.Contract.Unpause(&_SecurityToken.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_SecurityToken *SecurityTokenTransactorSession) Unpause() (*types.Transaction, error) {
	return _SecurityToken.Contract.Unpause(&_SecurityToken.TransactOpts)
}

// SecurityTokenAgentSetIterator is returned from FilterAgentSet and is used to iterate over the raw logs and unpacked data for AgentSet events raised by the SecurityToken contract.
type SecurityTokenAgentSetIterator struct {
	Event *SecurityTokenAgentSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenAgentSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenAgentSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenAgentSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenAgentSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenAgentSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenAgentSet represents a AgentSet event raised by the SecurityToken contract.
type SecurityTokenAgentSet struct {
	Agent       common.Address
	Institution [32]byte
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAgentSet is a free log retrieval operation binding the contract event 0xe34b6d2e61b2d2c767692c6b156f14bf7c8ce033dea687128e043fa156e51d8d.
//
// Solidity: event AgentSet(address indexed agent, bytes32 indexed institution)
func (_SecurityToken *SecurityTokenFilterer) FilterAgentSet(opts *bind.FilterOpts, agent []common.Address, institution [][32]byte) (*SecurityTokenAgentSetIterator, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}
	var institutionRule []interface{}
	for _, institutionItem := range institution {
		institutionRule = append(institutionRule, institutionItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "AgentSet", agentRule, institutionRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenAgentSetIterator{contract: _SecurityToken.contract, event: "AgentSet", logs: logs, sub: sub}, nil
}

// WatchAgentSet is a free log subscription operation binding the contract event 0xe34b6d2e61b2d2c767692c6b156f14bf7c8ce033dea687128e043fa156e51d8d.
//
// Solidity: event AgentSet(address indexed agent, bytes32 indexed institution)
func (_SecurityToken *SecurityTokenFilterer) WatchAgentSet(opts *bind.WatchOpts, sink chan<- *SecurityTokenAgentSet, agent []common.Address, institution [][32]byte) (event.Subscription, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}
	var institutionRule []interface{}
	for _, institutionItem := range institution {
		institutionRule = append(institutionRule, institutionItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "AgentSet", agentRule, institutionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenAgentSet)
				if err := _SecurityToken.contract.UnpackLog(event, "AgentSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAgentSet is a log parse operation binding the contract event 0xe34b6d2e61b2d2c767692c6b156f14bf7c8ce033dea687128e043fa156e51d8d.
//
// Solidity: event AgentSet(address indexed agent, bytes32 indexed institution)
func (_SecurityToken *SecurityTokenFilterer) ParseAgentSet(log types.Log) (*SecurityTokenAgentSet, error) {
	event := new(SecurityTokenAgentSet)
	if err := _SecurityToken.contract.UnpackLog(event, "AgentSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the SecurityToken contract.
type SecurityTokenApprovalIterator struct {
	Event *SecurityTokenApproval // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenApproval)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenApproval)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenApproval represents a Approval event raised by the SecurityToken contract.
type SecurityTokenApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_SecurityToken *SecurityTokenFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*SecurityTokenApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenApprovalIterator{contract: _SecurityToken.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_SecurityToken *SecurityTokenFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *SecurityTokenApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenApproval)
				if err := _SecurityToken.contract.UnpackLog(event, "Approval", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_SecurityToken *SecurityTokenFilterer) ParseApproval(log types.Log) (*SecurityTokenApproval, error) {
	event := new(SecurityTokenApproval)
	if err := _SecurityToken.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenBookTransferIterator is returned from FilterBookTransfer and is used to iterate over the raw logs and unpacked data for BookTransfer events raised by the SecurityToken contract.
type SecurityTokenBookTransferIterator struct {
	Event *SecurityTokenBookTransfer // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenBookTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenBookTransfer)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenBookTransfer)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenBookTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenBookTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenBookTransfer represents a BookTransfer event raised by the SecurityToken contract.
type SecurityTokenBookTransfer struct {
	InstructionId [32]byte
	From          common.Address
	To            common.Address
	Amount        *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterBookTransfer is a free log retrieval operation binding the contract event 0xe9afc0882f926b6f6a30ad89297aa3d4534cee03c8fe52b2fb642b569eaf0257.
//
// Solidity: event BookTransfer(bytes32 indexed instructionId, address indexed from, address indexed to, uint256 amount)
func (_SecurityToken *SecurityTokenFilterer) FilterBookTransfer(opts *bind.FilterOpts, instructionId [][32]byte, from []common.Address, to []common.Address) (*SecurityTokenBookTransferIterator, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "BookTransfer", instructionIdRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenBookTransferIterator{contract: _SecurityToken.contract, event: "BookTransfer", logs: logs, sub: sub}, nil
}

// WatchBookTransfer is a free log subscription operation binding the contract event 0xe9afc0882f926b6f6a30ad89297aa3d4534cee03c8fe52b2fb642b569eaf0257.
//
// Solidity: event BookTransfer(bytes32 indexed instructionId, address indexed from, address indexed to, uint256 amount)
func (_SecurityToken *SecurityTokenFilterer) WatchBookTransfer(opts *bind.WatchOpts, sink chan<- *SecurityTokenBookTransfer, instructionId [][32]byte, from []common.Address, to []common.Address) (event.Subscription, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "BookTransfer", instructionIdRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenBookTransfer)
				if err := _SecurityToken.contract.UnpackLog(event, "BookTransfer", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBookTransfer is a log parse operation binding the contract event 0xe9afc0882f926b6f6a30ad89297aa3d4534cee03c8fe52b2fb642b569eaf0257.
//
// Solidity: event BookTransfer(bytes32 indexed instructionId, address indexed from, address indexed to, uint256 amount)
func (_SecurityToken *SecurityTokenFilterer) ParseBookTransfer(log types.Log) (*SecurityTokenBookTransfer, error) {
	event := new(SecurityTokenBookTransfer)
	if err := _SecurityToken.contract.UnpackLog(event, "BookTransfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenIssuedIterator is returned from FilterIssued and is used to iterate over the raw logs and unpacked data for Issued events raised by the SecurityToken contract.
type SecurityTokenIssuedIterator struct {
	Event *SecurityTokenIssued // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenIssuedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenIssued)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenIssued)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenIssuedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenIssuedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenIssued represents a Issued event raised by the SecurityToken contract.
type SecurityTokenIssued struct {
	InstructionId [32]byte
	To            common.Address
	Amount        *big.Int
	BalanceAfter  *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterIssued is a free log retrieval operation binding the contract event 0xf720ec1616959b36c18456ab38551cd11b1af37e625ba3e9247de197322b1fbe.
//
// Solidity: event Issued(bytes32 indexed instructionId, address indexed to, uint256 amount, uint256 balanceAfter)
func (_SecurityToken *SecurityTokenFilterer) FilterIssued(opts *bind.FilterOpts, instructionId [][32]byte, to []common.Address) (*SecurityTokenIssuedIterator, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "Issued", instructionIdRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenIssuedIterator{contract: _SecurityToken.contract, event: "Issued", logs: logs, sub: sub}, nil
}

// WatchIssued is a free log subscription operation binding the contract event 0xf720ec1616959b36c18456ab38551cd11b1af37e625ba3e9247de197322b1fbe.
//
// Solidity: event Issued(bytes32 indexed instructionId, address indexed to, uint256 amount, uint256 balanceAfter)
func (_SecurityToken *SecurityTokenFilterer) WatchIssued(opts *bind.WatchOpts, sink chan<- *SecurityTokenIssued, instructionId [][32]byte, to []common.Address) (event.Subscription, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "Issued", instructionIdRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenIssued)
				if err := _SecurityToken.contract.UnpackLog(event, "Issued", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseIssued is a log parse operation binding the contract event 0xf720ec1616959b36c18456ab38551cd11b1af37e625ba3e9247de197322b1fbe.
//
// Solidity: event Issued(bytes32 indexed instructionId, address indexed to, uint256 amount, uint256 balanceAfter)
func (_SecurityToken *SecurityTokenFilterer) ParseIssued(log types.Log) (*SecurityTokenIssued, error) {
	event := new(SecurityTokenIssued)
	if err := _SecurityToken.contract.UnpackLog(event, "Issued", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the SecurityToken contract.
type SecurityTokenPausedIterator struct {
	Event *SecurityTokenPaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenPaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenPaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenPaused represents a Paused event raised by the SecurityToken contract.
type SecurityTokenPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_SecurityToken *SecurityTokenFilterer) FilterPaused(opts *bind.FilterOpts) (*SecurityTokenPausedIterator, error) {

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &SecurityTokenPausedIterator{contract: _SecurityToken.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_SecurityToken *SecurityTokenFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *SecurityTokenPaused) (event.Subscription, error) {

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenPaused)
				if err := _SecurityToken.contract.UnpackLog(event, "Paused", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_SecurityToken *SecurityTokenFilterer) ParsePaused(log types.Log) (*SecurityTokenPaused, error) {
	event := new(SecurityTokenPaused)
	if err := _SecurityToken.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenPledgeReleasedIterator is returned from FilterPledgeReleased and is used to iterate over the raw logs and unpacked data for PledgeReleased events raised by the SecurityToken contract.
type SecurityTokenPledgeReleasedIterator struct {
	Event *SecurityTokenPledgeReleased // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenPledgeReleasedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenPledgeReleased)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenPledgeReleased)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenPledgeReleasedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenPledgeReleasedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenPledgeReleased represents a PledgeReleased event raised by the SecurityToken contract.
type SecurityTokenPledgeReleased struct {
	InstructionId [32]byte
	Holder        common.Address
	Pledgee       common.Address
	Amount        *big.Int
	PledgedAfter  *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterPledgeReleased is a free log retrieval operation binding the contract event 0x1076aa399ac93d377478701fd266f1c5d2e948e1eb77ee5a5fe165c760231c45.
//
// Solidity: event PledgeReleased(bytes32 indexed instructionId, address indexed holder, address indexed pledgee, uint256 amount, uint256 pledgedAfter)
func (_SecurityToken *SecurityTokenFilterer) FilterPledgeReleased(opts *bind.FilterOpts, instructionId [][32]byte, holder []common.Address, pledgee []common.Address) (*SecurityTokenPledgeReleasedIterator, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}
	var pledgeeRule []interface{}
	for _, pledgeeItem := range pledgee {
		pledgeeRule = append(pledgeeRule, pledgeeItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "PledgeReleased", instructionIdRule, holderRule, pledgeeRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenPledgeReleasedIterator{contract: _SecurityToken.contract, event: "PledgeReleased", logs: logs, sub: sub}, nil
}

// WatchPledgeReleased is a free log subscription operation binding the contract event 0x1076aa399ac93d377478701fd266f1c5d2e948e1eb77ee5a5fe165c760231c45.
//
// Solidity: event PledgeReleased(bytes32 indexed instructionId, address indexed holder, address indexed pledgee, uint256 amount, uint256 pledgedAfter)
func (_SecurityToken *SecurityTokenFilterer) WatchPledgeReleased(opts *bind.WatchOpts, sink chan<- *SecurityTokenPledgeReleased, instructionId [][32]byte, holder []common.Address, pledgee []common.Address) (event.Subscription, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}
	var pledgeeRule []interface{}
	for _, pledgeeItem := range pledgee {
		pledgeeRule = append(pledgeeRule, pledgeeItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "PledgeReleased", instructionIdRule, holderRule, pledgeeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenPledgeReleased)
				if err := _SecurityToken.contract.UnpackLog(event, "PledgeReleased", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePledgeReleased is a log parse operation binding the contract event 0x1076aa399ac93d377478701fd266f1c5d2e948e1eb77ee5a5fe165c760231c45.
//
// Solidity: event PledgeReleased(bytes32 indexed instructionId, address indexed holder, address indexed pledgee, uint256 amount, uint256 pledgedAfter)
func (_SecurityToken *SecurityTokenFilterer) ParsePledgeReleased(log types.Log) (*SecurityTokenPledgeReleased, error) {
	event := new(SecurityTokenPledgeReleased)
	if err := _SecurityToken.contract.UnpackLog(event, "PledgeReleased", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenPledgedIterator is returned from FilterPledged and is used to iterate over the raw logs and unpacked data for Pledged events raised by the SecurityToken contract.
type SecurityTokenPledgedIterator struct {
	Event *SecurityTokenPledged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenPledgedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenPledged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenPledged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenPledgedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenPledgedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenPledged represents a Pledged event raised by the SecurityToken contract.
type SecurityTokenPledged struct {
	InstructionId [32]byte
	Holder        common.Address
	Pledgee       common.Address
	Amount        *big.Int
	PledgedAfter  *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterPledged is a free log retrieval operation binding the contract event 0x5cea2999dd4b10517406aee065031ce3c53367043aaca691d25ece27df005cdc.
//
// Solidity: event Pledged(bytes32 indexed instructionId, address indexed holder, address indexed pledgee, uint256 amount, uint256 pledgedAfter)
func (_SecurityToken *SecurityTokenFilterer) FilterPledged(opts *bind.FilterOpts, instructionId [][32]byte, holder []common.Address, pledgee []common.Address) (*SecurityTokenPledgedIterator, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}
	var pledgeeRule []interface{}
	for _, pledgeeItem := range pledgee {
		pledgeeRule = append(pledgeeRule, pledgeeItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "Pledged", instructionIdRule, holderRule, pledgeeRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenPledgedIterator{contract: _SecurityToken.contract, event: "Pledged", logs: logs, sub: sub}, nil
}

// WatchPledged is a free log subscription operation binding the contract event 0x5cea2999dd4b10517406aee065031ce3c53367043aaca691d25ece27df005cdc.
//
// Solidity: event Pledged(bytes32 indexed instructionId, address indexed holder, address indexed pledgee, uint256 amount, uint256 pledgedAfter)
func (_SecurityToken *SecurityTokenFilterer) WatchPledged(opts *bind.WatchOpts, sink chan<- *SecurityTokenPledged, instructionId [][32]byte, holder []common.Address, pledgee []common.Address) (event.Subscription, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}
	var pledgeeRule []interface{}
	for _, pledgeeItem := range pledgee {
		pledgeeRule = append(pledgeeRule, pledgeeItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "Pledged", instructionIdRule, holderRule, pledgeeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenPledged)
				if err := _SecurityToken.contract.UnpackLog(event, "Pledged", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePledged is a log parse operation binding the contract event 0x5cea2999dd4b10517406aee065031ce3c53367043aaca691d25ece27df005cdc.
//
// Solidity: event Pledged(bytes32 indexed instructionId, address indexed holder, address indexed pledgee, uint256 amount, uint256 pledgedAfter)
func (_SecurityToken *SecurityTokenFilterer) ParsePledged(log types.Log) (*SecurityTokenPledged, error) {
	event := new(SecurityTokenPledged)
	if err := _SecurityToken.contract.UnpackLog(event, "Pledged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenRedeemedIterator is returned from FilterRedeemed and is used to iterate over the raw logs and unpacked data for Redeemed events raised by the SecurityToken contract.
type SecurityTokenRedeemedIterator struct {
	Event *SecurityTokenRedeemed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenRedeemedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenRedeemed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenRedeemed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenRedeemedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenRedeemedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenRedeemed represents a Redeemed event raised by the SecurityToken contract.
type SecurityTokenRedeemed struct {
	InstructionId [32]byte
	From          common.Address
	Amount        *big.Int
	BalanceAfter  *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterRedeemed is a free log retrieval operation binding the contract event 0x8dfe2e4992c35f0c2e1a1ae78bde2b832d7fabb19bb9e73ec22c5cc2ee89db23.
//
// Solidity: event Redeemed(bytes32 indexed instructionId, address indexed from, uint256 amount, uint256 balanceAfter)
func (_SecurityToken *SecurityTokenFilterer) FilterRedeemed(opts *bind.FilterOpts, instructionId [][32]byte, from []common.Address) (*SecurityTokenRedeemedIterator, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "Redeemed", instructionIdRule, fromRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenRedeemedIterator{contract: _SecurityToken.contract, event: "Redeemed", logs: logs, sub: sub}, nil
}

// WatchRedeemed is a free log subscription operation binding the contract event 0x8dfe2e4992c35f0c2e1a1ae78bde2b832d7fabb19bb9e73ec22c5cc2ee89db23.
//
// Solidity: event Redeemed(bytes32 indexed instructionId, address indexed from, uint256 amount, uint256 balanceAfter)
func (_SecurityToken *SecurityTokenFilterer) WatchRedeemed(opts *bind.WatchOpts, sink chan<- *SecurityTokenRedeemed, instructionId [][32]byte, from []common.Address) (event.Subscription, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "Redeemed", instructionIdRule, fromRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenRedeemed)
				if err := _SecurityToken.contract.UnpackLog(event, "Redeemed", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRedeemed is a log parse operation binding the contract event 0x8dfe2e4992c35f0c2e1a1ae78bde2b832d7fabb19bb9e73ec22c5cc2ee89db23.
//
// Solidity: event Redeemed(bytes32 indexed instructionId, address indexed from, uint256 amount, uint256 balanceAfter)
func (_SecurityToken *SecurityTokenFilterer) ParseRedeemed(log types.Log) (*SecurityTokenRedeemed, error) {
	event := new(SecurityTokenRedeemed)
	if err := _SecurityToken.contract.UnpackLog(event, "Redeemed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenRestrictedIterator is returned from FilterRestricted and is used to iterate over the raw logs and unpacked data for Restricted events raised by the SecurityToken contract.
type SecurityTokenRestrictedIterator struct {
	Event *SecurityTokenRestricted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenRestrictedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenRestricted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenRestricted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenRestrictedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenRestrictedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenRestricted represents a Restricted event raised by the SecurityToken contract.
type SecurityTokenRestricted struct {
	InstructionId   [32]byte
	Holder          common.Address
	Reason          uint16
	Amount          *big.Int
	RestrictedAfter *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterRestricted is a free log retrieval operation binding the contract event 0xe0922e7bbab538c684542e02d4f4f5a0e79649840567a4f0b754a4ca5451dba2.
//
// Solidity: event Restricted(bytes32 indexed instructionId, address indexed holder, uint16 indexed reason, uint256 amount, uint256 restrictedAfter)
func (_SecurityToken *SecurityTokenFilterer) FilterRestricted(opts *bind.FilterOpts, instructionId [][32]byte, holder []common.Address, reason []uint16) (*SecurityTokenRestrictedIterator, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}
	var reasonRule []interface{}
	for _, reasonItem := range reason {
		reasonRule = append(reasonRule, reasonItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "Restricted", instructionIdRule, holderRule, reasonRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenRestrictedIterator{contract: _SecurityToken.contract, event: "Restricted", logs: logs, sub: sub}, nil
}

// WatchRestricted is a free log subscription operation binding the contract event 0xe0922e7bbab538c684542e02d4f4f5a0e79649840567a4f0b754a4ca5451dba2.
//
// Solidity: event Restricted(bytes32 indexed instructionId, address indexed holder, uint16 indexed reason, uint256 amount, uint256 restrictedAfter)
func (_SecurityToken *SecurityTokenFilterer) WatchRestricted(opts *bind.WatchOpts, sink chan<- *SecurityTokenRestricted, instructionId [][32]byte, holder []common.Address, reason []uint16) (event.Subscription, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}
	var reasonRule []interface{}
	for _, reasonItem := range reason {
		reasonRule = append(reasonRule, reasonItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "Restricted", instructionIdRule, holderRule, reasonRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenRestricted)
				if err := _SecurityToken.contract.UnpackLog(event, "Restricted", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRestricted is a log parse operation binding the contract event 0xe0922e7bbab538c684542e02d4f4f5a0e79649840567a4f0b754a4ca5451dba2.
//
// Solidity: event Restricted(bytes32 indexed instructionId, address indexed holder, uint16 indexed reason, uint256 amount, uint256 restrictedAfter)
func (_SecurityToken *SecurityTokenFilterer) ParseRestricted(log types.Log) (*SecurityTokenRestricted, error) {
	event := new(SecurityTokenRestricted)
	if err := _SecurityToken.contract.UnpackLog(event, "Restricted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenRestrictionReleasedIterator is returned from FilterRestrictionReleased and is used to iterate over the raw logs and unpacked data for RestrictionReleased events raised by the SecurityToken contract.
type SecurityTokenRestrictionReleasedIterator struct {
	Event *SecurityTokenRestrictionReleased // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenRestrictionReleasedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenRestrictionReleased)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenRestrictionReleased)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenRestrictionReleasedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenRestrictionReleasedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenRestrictionReleased represents a RestrictionReleased event raised by the SecurityToken contract.
type SecurityTokenRestrictionReleased struct {
	InstructionId   [32]byte
	Holder          common.Address
	Reason          uint16
	Amount          *big.Int
	RestrictedAfter *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterRestrictionReleased is a free log retrieval operation binding the contract event 0xab70b43d72ff2e91f05850c0ebf6294baab752f6d785cb3142e14d96980a30a4.
//
// Solidity: event RestrictionReleased(bytes32 indexed instructionId, address indexed holder, uint16 indexed reason, uint256 amount, uint256 restrictedAfter)
func (_SecurityToken *SecurityTokenFilterer) FilterRestrictionReleased(opts *bind.FilterOpts, instructionId [][32]byte, holder []common.Address, reason []uint16) (*SecurityTokenRestrictionReleasedIterator, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}
	var reasonRule []interface{}
	for _, reasonItem := range reason {
		reasonRule = append(reasonRule, reasonItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "RestrictionReleased", instructionIdRule, holderRule, reasonRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenRestrictionReleasedIterator{contract: _SecurityToken.contract, event: "RestrictionReleased", logs: logs, sub: sub}, nil
}

// WatchRestrictionReleased is a free log subscription operation binding the contract event 0xab70b43d72ff2e91f05850c0ebf6294baab752f6d785cb3142e14d96980a30a4.
//
// Solidity: event RestrictionReleased(bytes32 indexed instructionId, address indexed holder, uint16 indexed reason, uint256 amount, uint256 restrictedAfter)
func (_SecurityToken *SecurityTokenFilterer) WatchRestrictionReleased(opts *bind.WatchOpts, sink chan<- *SecurityTokenRestrictionReleased, instructionId [][32]byte, holder []common.Address, reason []uint16) (event.Subscription, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}
	var reasonRule []interface{}
	for _, reasonItem := range reason {
		reasonRule = append(reasonRule, reasonItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "RestrictionReleased", instructionIdRule, holderRule, reasonRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenRestrictionReleased)
				if err := _SecurityToken.contract.UnpackLog(event, "RestrictionReleased", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRestrictionReleased is a log parse operation binding the contract event 0xab70b43d72ff2e91f05850c0ebf6294baab752f6d785cb3142e14d96980a30a4.
//
// Solidity: event RestrictionReleased(bytes32 indexed instructionId, address indexed holder, uint16 indexed reason, uint256 amount, uint256 restrictedAfter)
func (_SecurityToken *SecurityTokenFilterer) ParseRestrictionReleased(log types.Log) (*SecurityTokenRestrictionReleased, error) {
	event := new(SecurityTokenRestrictionReleased)
	if err := _SecurityToken.contract.UnpackLog(event, "RestrictionReleased", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the SecurityToken contract.
type SecurityTokenRoleAdminChangedIterator struct {
	Event *SecurityTokenRoleAdminChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenRoleAdminChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenRoleAdminChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenRoleAdminChanged represents a RoleAdminChanged event raised by the SecurityToken contract.
type SecurityTokenRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_SecurityToken *SecurityTokenFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*SecurityTokenRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenRoleAdminChangedIterator{contract: _SecurityToken.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_SecurityToken *SecurityTokenFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *SecurityTokenRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenRoleAdminChanged)
				if err := _SecurityToken.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_SecurityToken *SecurityTokenFilterer) ParseRoleAdminChanged(log types.Log) (*SecurityTokenRoleAdminChanged, error) {
	event := new(SecurityTokenRoleAdminChanged)
	if err := _SecurityToken.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the SecurityToken contract.
type SecurityTokenRoleGrantedIterator struct {
	Event *SecurityTokenRoleGranted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenRoleGranted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenRoleGranted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenRoleGranted represents a RoleGranted event raised by the SecurityToken contract.
type SecurityTokenRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_SecurityToken *SecurityTokenFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*SecurityTokenRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenRoleGrantedIterator{contract: _SecurityToken.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_SecurityToken *SecurityTokenFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *SecurityTokenRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenRoleGranted)
				if err := _SecurityToken.contract.UnpackLog(event, "RoleGranted", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_SecurityToken *SecurityTokenFilterer) ParseRoleGranted(log types.Log) (*SecurityTokenRoleGranted, error) {
	event := new(SecurityTokenRoleGranted)
	if err := _SecurityToken.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the SecurityToken contract.
type SecurityTokenRoleRevokedIterator struct {
	Event *SecurityTokenRoleRevoked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenRoleRevoked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenRoleRevoked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenRoleRevoked represents a RoleRevoked event raised by the SecurityToken contract.
type SecurityTokenRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_SecurityToken *SecurityTokenFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*SecurityTokenRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenRoleRevokedIterator{contract: _SecurityToken.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_SecurityToken *SecurityTokenFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *SecurityTokenRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenRoleRevoked)
				if err := _SecurityToken.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_SecurityToken *SecurityTokenFilterer) ParseRoleRevoked(log types.Log) (*SecurityTokenRoleRevoked, error) {
	event := new(SecurityTokenRoleRevoked)
	if err := _SecurityToken.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenSeizedIterator is returned from FilterSeized and is used to iterate over the raw logs and unpacked data for Seized events raised by the SecurityToken contract.
type SecurityTokenSeizedIterator struct {
	Event *SecurityTokenSeized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenSeizedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenSeized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenSeized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenSeizedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenSeizedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenSeized represents a Seized event raised by the SecurityToken contract.
type SecurityTokenSeized struct {
	InstructionId [32]byte
	Holder        common.Address
	Amount        *big.Int
	SeizedAfter   *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterSeized is a free log retrieval operation binding the contract event 0x686e0ad46596b26cf49e665452aaaf503b824c3463b7350457027d31cd0b297f.
//
// Solidity: event Seized(bytes32 indexed instructionId, address indexed holder, uint256 amount, uint256 seizedAfter)
func (_SecurityToken *SecurityTokenFilterer) FilterSeized(opts *bind.FilterOpts, instructionId [][32]byte, holder []common.Address) (*SecurityTokenSeizedIterator, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "Seized", instructionIdRule, holderRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenSeizedIterator{contract: _SecurityToken.contract, event: "Seized", logs: logs, sub: sub}, nil
}

// WatchSeized is a free log subscription operation binding the contract event 0x686e0ad46596b26cf49e665452aaaf503b824c3463b7350457027d31cd0b297f.
//
// Solidity: event Seized(bytes32 indexed instructionId, address indexed holder, uint256 amount, uint256 seizedAfter)
func (_SecurityToken *SecurityTokenFilterer) WatchSeized(opts *bind.WatchOpts, sink chan<- *SecurityTokenSeized, instructionId [][32]byte, holder []common.Address) (event.Subscription, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "Seized", instructionIdRule, holderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenSeized)
				if err := _SecurityToken.contract.UnpackLog(event, "Seized", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSeized is a log parse operation binding the contract event 0x686e0ad46596b26cf49e665452aaaf503b824c3463b7350457027d31cd0b297f.
//
// Solidity: event Seized(bytes32 indexed instructionId, address indexed holder, uint256 amount, uint256 seizedAfter)
func (_SecurityToken *SecurityTokenFilterer) ParseSeized(log types.Log) (*SecurityTokenSeized, error) {
	event := new(SecurityTokenSeized)
	if err := _SecurityToken.contract.UnpackLog(event, "Seized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenSeizureReleasedIterator is returned from FilterSeizureReleased and is used to iterate over the raw logs and unpacked data for SeizureReleased events raised by the SecurityToken contract.
type SecurityTokenSeizureReleasedIterator struct {
	Event *SecurityTokenSeizureReleased // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenSeizureReleasedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenSeizureReleased)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenSeizureReleased)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenSeizureReleasedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenSeizureReleasedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenSeizureReleased represents a SeizureReleased event raised by the SecurityToken contract.
type SecurityTokenSeizureReleased struct {
	InstructionId [32]byte
	Holder        common.Address
	Amount        *big.Int
	SeizedAfter   *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterSeizureReleased is a free log retrieval operation binding the contract event 0x70131c6e5f40ecfa2839efeeee2d404342f2d725fd9f46fdf6c1eb7b1a1336e1.
//
// Solidity: event SeizureReleased(bytes32 indexed instructionId, address indexed holder, uint256 amount, uint256 seizedAfter)
func (_SecurityToken *SecurityTokenFilterer) FilterSeizureReleased(opts *bind.FilterOpts, instructionId [][32]byte, holder []common.Address) (*SecurityTokenSeizureReleasedIterator, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "SeizureReleased", instructionIdRule, holderRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenSeizureReleasedIterator{contract: _SecurityToken.contract, event: "SeizureReleased", logs: logs, sub: sub}, nil
}

// WatchSeizureReleased is a free log subscription operation binding the contract event 0x70131c6e5f40ecfa2839efeeee2d404342f2d725fd9f46fdf6c1eb7b1a1336e1.
//
// Solidity: event SeizureReleased(bytes32 indexed instructionId, address indexed holder, uint256 amount, uint256 seizedAfter)
func (_SecurityToken *SecurityTokenFilterer) WatchSeizureReleased(opts *bind.WatchOpts, sink chan<- *SecurityTokenSeizureReleased, instructionId [][32]byte, holder []common.Address) (event.Subscription, error) {

	var instructionIdRule []interface{}
	for _, instructionIdItem := range instructionId {
		instructionIdRule = append(instructionIdRule, instructionIdItem)
	}
	var holderRule []interface{}
	for _, holderItem := range holder {
		holderRule = append(holderRule, holderItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "SeizureReleased", instructionIdRule, holderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenSeizureReleased)
				if err := _SecurityToken.contract.UnpackLog(event, "SeizureReleased", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSeizureReleased is a log parse operation binding the contract event 0x70131c6e5f40ecfa2839efeeee2d404342f2d725fd9f46fdf6c1eb7b1a1336e1.
//
// Solidity: event SeizureReleased(bytes32 indexed instructionId, address indexed holder, uint256 amount, uint256 seizedAfter)
func (_SecurityToken *SecurityTokenFilterer) ParseSeizureReleased(log types.Log) (*SecurityTokenSeizureReleased, error) {
	event := new(SecurityTokenSeizureReleased)
	if err := _SecurityToken.contract.UnpackLog(event, "SeizureReleased", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the SecurityToken contract.
type SecurityTokenTransferIterator struct {
	Event *SecurityTokenTransfer // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenTransfer)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenTransfer)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenTransfer represents a Transfer event raised by the SecurityToken contract.
type SecurityTokenTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_SecurityToken *SecurityTokenFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*SecurityTokenTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &SecurityTokenTransferIterator{contract: _SecurityToken.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_SecurityToken *SecurityTokenFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *SecurityTokenTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenTransfer)
				if err := _SecurityToken.contract.UnpackLog(event, "Transfer", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_SecurityToken *SecurityTokenFilterer) ParseTransfer(log types.Log) (*SecurityTokenTransfer, error) {
	event := new(SecurityTokenTransfer)
	if err := _SecurityToken.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SecurityTokenUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the SecurityToken contract.
type SecurityTokenUnpausedIterator struct {
	Event *SecurityTokenUnpaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SecurityTokenUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SecurityTokenUnpaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SecurityTokenUnpaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SecurityTokenUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SecurityTokenUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SecurityTokenUnpaused represents a Unpaused event raised by the SecurityToken contract.
type SecurityTokenUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_SecurityToken *SecurityTokenFilterer) FilterUnpaused(opts *bind.FilterOpts) (*SecurityTokenUnpausedIterator, error) {

	logs, sub, err := _SecurityToken.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &SecurityTokenUnpausedIterator{contract: _SecurityToken.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_SecurityToken *SecurityTokenFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *SecurityTokenUnpaused) (event.Subscription, error) {

	logs, sub, err := _SecurityToken.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SecurityTokenUnpaused)
				if err := _SecurityToken.contract.UnpackLog(event, "Unpaused", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_SecurityToken *SecurityTokenFilterer) ParseUnpaused(log types.Log) (*SecurityTokenUnpaused, error) {
	event := new(SecurityTokenUnpaused)
	if err := _SecurityToken.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
