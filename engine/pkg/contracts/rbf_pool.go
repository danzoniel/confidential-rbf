// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contracts

import (
	"errors"
	"math/big"
	"strings"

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
)

// RBFPoolMetaData contains all meta data concerning the RBFPool contract.
var RBFPoolMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"_tokenName\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_tokenSymbol\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_paymentToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_startup\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_platformAdmin\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_platformFeeRecipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_defaultPool\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_fundingGoal\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_duration\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_capMultiplierBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_platformOriginationFeeBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_defaultFundFeeBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_platformServicingFeeBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"accRevenuePerShare\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"allowance\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"approve\",\"inputs\":[{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"balanceOf\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"claimFinalAndBurn\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"claimRefund\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"claimRoyalty\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"claimedStartupFunds\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"deadline\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"decimals\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"pure\"},{\"type\":\"function\",\"name\":\"declareDefault\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"defaultFundFeeBps\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"defaultPool\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"depositRoyalty\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"fundingGoal\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getPendingRoyalty\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"invest\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"name\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"netStartupAllocation\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"paymentToken\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pendingRewards\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"platformFeeRecipient\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"platformOriginationFeeBps\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"platformServicingFeeBps\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"repaymentCap\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"rewardDebt\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"startup\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"state\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"enumRBFPool.PoolState\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"symbol\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalFunded\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalRepaid\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalSupply\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transfer\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferFrom\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"unlockTranche\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"unlockedFunds\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdrawUnlockedFunds\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Approval\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"spender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FinalSettlementClaimed\",\"inputs\":[{\"name\":\"investor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"tokensBurned\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"finalPayout\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Funded\",\"inputs\":[{\"name\":\"investor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PoolActivated\",\"inputs\":[{\"name\":\"netStartupFunds\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"platformFee\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"defaultFundFee\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PoolCompleted\",\"inputs\":[],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PoolDeclaredDefault\",\"inputs\":[],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RefundClaimed\",\"inputs\":[{\"name\":\"investor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoyaltyClaimed\",\"inputs\":[{\"name\":\"investor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoyaltyDeposited\",\"inputs\":[{\"name\":\"grossAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"netRoyalty\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"feeDeducted\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"StartupWithdrawn\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"TrancheUnlocked\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Transfer\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"ERC20InsufficientAllowance\",\"inputs\":[{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"allowance\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"needed\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"ERC20InsufficientBalance\",\"inputs\":[{\"name\":\"sender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"balance\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"needed\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"ERC20InvalidApprover\",\"inputs\":[{\"name\":\"approver\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC20InvalidReceiver\",\"inputs\":[{\"name\":\"receiver\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC20InvalidSender\",\"inputs\":[{\"name\":\"sender\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC20InvalidSpender\",\"inputs\":[{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ReentrancyGuardReentrantCall\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SafeERC20FailedOperation\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}]}]",
}

// RBFPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use RBFPoolMetaData.ABI instead.
var RBFPoolABI = RBFPoolMetaData.ABI

// RBFPool is an auto generated Go binding around an Ethereum contract.
type RBFPool struct {
	RBFPoolCaller     // Read-only binding to the contract
	RBFPoolTransactor // Write-only binding to the contract
	RBFPoolFilterer   // Log filterer for contract events
}

// RBFPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type RBFPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RBFPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RBFPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RBFPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RBFPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RBFPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RBFPoolSession struct {
	Contract     *RBFPool          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// RBFPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RBFPoolCallerSession struct {
	Contract *RBFPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// RBFPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RBFPoolTransactorSession struct {
	Contract     *RBFPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// RBFPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type RBFPoolRaw struct {
	Contract *RBFPool // Generic contract binding to access the raw methods on
}

// RBFPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RBFPoolCallerRaw struct {
	Contract *RBFPoolCaller // Generic read-only contract binding to access the raw methods on
}

// RBFPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RBFPoolTransactorRaw struct {
	Contract *RBFPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRBFPool creates a new instance of RBFPool, bound to a specific deployed contract.
func NewRBFPool(address common.Address, backend bind.ContractBackend) (*RBFPool, error) {
	contract, err := bindRBFPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &RBFPool{RBFPoolCaller: RBFPoolCaller{contract: contract}, RBFPoolTransactor: RBFPoolTransactor{contract: contract}, RBFPoolFilterer: RBFPoolFilterer{contract: contract}}, nil
}

// NewRBFPoolCaller creates a new read-only instance of RBFPool, bound to a specific deployed contract.
func NewRBFPoolCaller(address common.Address, caller bind.ContractCaller) (*RBFPoolCaller, error) {
	contract, err := bindRBFPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RBFPoolCaller{contract: contract}, nil
}

// NewRBFPoolTransactor creates a new write-only instance of RBFPool, bound to a specific deployed contract.
func NewRBFPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*RBFPoolTransactor, error) {
	contract, err := bindRBFPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RBFPoolTransactor{contract: contract}, nil
}

// NewRBFPoolFilterer creates a new log filterer instance of RBFPool, bound to a specific deployed contract.
func NewRBFPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*RBFPoolFilterer, error) {
	contract, err := bindRBFPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RBFPoolFilterer{contract: contract}, nil
}

// bindRBFPool binds a generic wrapper to an already deployed contract.
func bindRBFPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RBFPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RBFPool *RBFPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RBFPool.Contract.RBFPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RBFPool *RBFPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RBFPool.Contract.RBFPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RBFPool *RBFPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RBFPool.Contract.RBFPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RBFPool *RBFPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RBFPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RBFPool *RBFPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RBFPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RBFPool *RBFPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RBFPool.Contract.contract.Transact(opts, method, params...)
}

// AccRevenuePerShare is a free data retrieval call binding the contract method 0xdf78b0ac.
//
// Solidity: function accRevenuePerShare() view returns(uint256)
func (_RBFPool *RBFPoolCaller) AccRevenuePerShare(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "accRevenuePerShare")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AccRevenuePerShare is a free data retrieval call binding the contract method 0xdf78b0ac.
//
// Solidity: function accRevenuePerShare() view returns(uint256)
func (_RBFPool *RBFPoolSession) AccRevenuePerShare() (*big.Int, error) {
	return _RBFPool.Contract.AccRevenuePerShare(&_RBFPool.CallOpts)
}

// AccRevenuePerShare is a free data retrieval call binding the contract method 0xdf78b0ac.
//
// Solidity: function accRevenuePerShare() view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) AccRevenuePerShare() (*big.Int, error) {
	return _RBFPool.Contract.AccRevenuePerShare(&_RBFPool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_RBFPool *RBFPoolCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_RBFPool *RBFPoolSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _RBFPool.Contract.Allowance(&_RBFPool.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _RBFPool.Contract.Allowance(&_RBFPool.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_RBFPool *RBFPoolCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_RBFPool *RBFPoolSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _RBFPool.Contract.BalanceOf(&_RBFPool.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _RBFPool.Contract.BalanceOf(&_RBFPool.CallOpts, account)
}

// ClaimedStartupFunds is a free data retrieval call binding the contract method 0xfc70c9da.
//
// Solidity: function claimedStartupFunds() view returns(uint256)
func (_RBFPool *RBFPoolCaller) ClaimedStartupFunds(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "claimedStartupFunds")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ClaimedStartupFunds is a free data retrieval call binding the contract method 0xfc70c9da.
//
// Solidity: function claimedStartupFunds() view returns(uint256)
func (_RBFPool *RBFPoolSession) ClaimedStartupFunds() (*big.Int, error) {
	return _RBFPool.Contract.ClaimedStartupFunds(&_RBFPool.CallOpts)
}

// ClaimedStartupFunds is a free data retrieval call binding the contract method 0xfc70c9da.
//
// Solidity: function claimedStartupFunds() view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) ClaimedStartupFunds() (*big.Int, error) {
	return _RBFPool.Contract.ClaimedStartupFunds(&_RBFPool.CallOpts)
}

// Deadline is a free data retrieval call binding the contract method 0x29dcb0cf.
//
// Solidity: function deadline() view returns(uint256)
func (_RBFPool *RBFPoolCaller) Deadline(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "deadline")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Deadline is a free data retrieval call binding the contract method 0x29dcb0cf.
//
// Solidity: function deadline() view returns(uint256)
func (_RBFPool *RBFPoolSession) Deadline() (*big.Int, error) {
	return _RBFPool.Contract.Deadline(&_RBFPool.CallOpts)
}

// Deadline is a free data retrieval call binding the contract method 0x29dcb0cf.
//
// Solidity: function deadline() view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) Deadline() (*big.Int, error) {
	return _RBFPool.Contract.Deadline(&_RBFPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_RBFPool *RBFPoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_RBFPool *RBFPoolSession) Decimals() (uint8, error) {
	return _RBFPool.Contract.Decimals(&_RBFPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_RBFPool *RBFPoolCallerSession) Decimals() (uint8, error) {
	return _RBFPool.Contract.Decimals(&_RBFPool.CallOpts)
}

// DefaultFundFeeBps is a free data retrieval call binding the contract method 0x43c60c82.
//
// Solidity: function defaultFundFeeBps() view returns(uint256)
func (_RBFPool *RBFPoolCaller) DefaultFundFeeBps(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "defaultFundFeeBps")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DefaultFundFeeBps is a free data retrieval call binding the contract method 0x43c60c82.
//
// Solidity: function defaultFundFeeBps() view returns(uint256)
func (_RBFPool *RBFPoolSession) DefaultFundFeeBps() (*big.Int, error) {
	return _RBFPool.Contract.DefaultFundFeeBps(&_RBFPool.CallOpts)
}

// DefaultFundFeeBps is a free data retrieval call binding the contract method 0x43c60c82.
//
// Solidity: function defaultFundFeeBps() view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) DefaultFundFeeBps() (*big.Int, error) {
	return _RBFPool.Contract.DefaultFundFeeBps(&_RBFPool.CallOpts)
}

// DefaultPool is a free data retrieval call binding the contract method 0x3cc74225.
//
// Solidity: function defaultPool() view returns(address)
func (_RBFPool *RBFPoolCaller) DefaultPool(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "defaultPool")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DefaultPool is a free data retrieval call binding the contract method 0x3cc74225.
//
// Solidity: function defaultPool() view returns(address)
func (_RBFPool *RBFPoolSession) DefaultPool() (common.Address, error) {
	return _RBFPool.Contract.DefaultPool(&_RBFPool.CallOpts)
}

// DefaultPool is a free data retrieval call binding the contract method 0x3cc74225.
//
// Solidity: function defaultPool() view returns(address)
func (_RBFPool *RBFPoolCallerSession) DefaultPool() (common.Address, error) {
	return _RBFPool.Contract.DefaultPool(&_RBFPool.CallOpts)
}

// FundingGoal is a free data retrieval call binding the contract method 0x7a3a0e84.
//
// Solidity: function fundingGoal() view returns(uint256)
func (_RBFPool *RBFPoolCaller) FundingGoal(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "fundingGoal")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FundingGoal is a free data retrieval call binding the contract method 0x7a3a0e84.
//
// Solidity: function fundingGoal() view returns(uint256)
func (_RBFPool *RBFPoolSession) FundingGoal() (*big.Int, error) {
	return _RBFPool.Contract.FundingGoal(&_RBFPool.CallOpts)
}

// FundingGoal is a free data retrieval call binding the contract method 0x7a3a0e84.
//
// Solidity: function fundingGoal() view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) FundingGoal() (*big.Int, error) {
	return _RBFPool.Contract.FundingGoal(&_RBFPool.CallOpts)
}

// GetPendingRoyalty is a free data retrieval call binding the contract method 0x04d8adca.
//
// Solidity: function getPendingRoyalty(address account) view returns(uint256)
func (_RBFPool *RBFPoolCaller) GetPendingRoyalty(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "getPendingRoyalty", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPendingRoyalty is a free data retrieval call binding the contract method 0x04d8adca.
//
// Solidity: function getPendingRoyalty(address account) view returns(uint256)
func (_RBFPool *RBFPoolSession) GetPendingRoyalty(account common.Address) (*big.Int, error) {
	return _RBFPool.Contract.GetPendingRoyalty(&_RBFPool.CallOpts, account)
}

// GetPendingRoyalty is a free data retrieval call binding the contract method 0x04d8adca.
//
// Solidity: function getPendingRoyalty(address account) view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) GetPendingRoyalty(account common.Address) (*big.Int, error) {
	return _RBFPool.Contract.GetPendingRoyalty(&_RBFPool.CallOpts, account)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_RBFPool *RBFPoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_RBFPool *RBFPoolSession) Name() (string, error) {
	return _RBFPool.Contract.Name(&_RBFPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_RBFPool *RBFPoolCallerSession) Name() (string, error) {
	return _RBFPool.Contract.Name(&_RBFPool.CallOpts)
}

// NetStartupAllocation is a free data retrieval call binding the contract method 0x16c135f7.
//
// Solidity: function netStartupAllocation() view returns(uint256)
func (_RBFPool *RBFPoolCaller) NetStartupAllocation(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "netStartupAllocation")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// NetStartupAllocation is a free data retrieval call binding the contract method 0x16c135f7.
//
// Solidity: function netStartupAllocation() view returns(uint256)
func (_RBFPool *RBFPoolSession) NetStartupAllocation() (*big.Int, error) {
	return _RBFPool.Contract.NetStartupAllocation(&_RBFPool.CallOpts)
}

// NetStartupAllocation is a free data retrieval call binding the contract method 0x16c135f7.
//
// Solidity: function netStartupAllocation() view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) NetStartupAllocation() (*big.Int, error) {
	return _RBFPool.Contract.NetStartupAllocation(&_RBFPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RBFPool *RBFPoolCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RBFPool *RBFPoolSession) Owner() (common.Address, error) {
	return _RBFPool.Contract.Owner(&_RBFPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RBFPool *RBFPoolCallerSession) Owner() (common.Address, error) {
	return _RBFPool.Contract.Owner(&_RBFPool.CallOpts)
}

// PaymentToken is a free data retrieval call binding the contract method 0x3013ce29.
//
// Solidity: function paymentToken() view returns(address)
func (_RBFPool *RBFPoolCaller) PaymentToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "paymentToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PaymentToken is a free data retrieval call binding the contract method 0x3013ce29.
//
// Solidity: function paymentToken() view returns(address)
func (_RBFPool *RBFPoolSession) PaymentToken() (common.Address, error) {
	return _RBFPool.Contract.PaymentToken(&_RBFPool.CallOpts)
}

// PaymentToken is a free data retrieval call binding the contract method 0x3013ce29.
//
// Solidity: function paymentToken() view returns(address)
func (_RBFPool *RBFPoolCallerSession) PaymentToken() (common.Address, error) {
	return _RBFPool.Contract.PaymentToken(&_RBFPool.CallOpts)
}

// PendingRewards is a free data retrieval call binding the contract method 0x31d7a262.
//
// Solidity: function pendingRewards(address ) view returns(uint256)
func (_RBFPool *RBFPoolCaller) PendingRewards(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "pendingRewards", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PendingRewards is a free data retrieval call binding the contract method 0x31d7a262.
//
// Solidity: function pendingRewards(address ) view returns(uint256)
func (_RBFPool *RBFPoolSession) PendingRewards(arg0 common.Address) (*big.Int, error) {
	return _RBFPool.Contract.PendingRewards(&_RBFPool.CallOpts, arg0)
}

// PendingRewards is a free data retrieval call binding the contract method 0x31d7a262.
//
// Solidity: function pendingRewards(address ) view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) PendingRewards(arg0 common.Address) (*big.Int, error) {
	return _RBFPool.Contract.PendingRewards(&_RBFPool.CallOpts, arg0)
}

// PlatformFeeRecipient is a free data retrieval call binding the contract method 0xeb13554f.
//
// Solidity: function platformFeeRecipient() view returns(address)
func (_RBFPool *RBFPoolCaller) PlatformFeeRecipient(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "platformFeeRecipient")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PlatformFeeRecipient is a free data retrieval call binding the contract method 0xeb13554f.
//
// Solidity: function platformFeeRecipient() view returns(address)
func (_RBFPool *RBFPoolSession) PlatformFeeRecipient() (common.Address, error) {
	return _RBFPool.Contract.PlatformFeeRecipient(&_RBFPool.CallOpts)
}

// PlatformFeeRecipient is a free data retrieval call binding the contract method 0xeb13554f.
//
// Solidity: function platformFeeRecipient() view returns(address)
func (_RBFPool *RBFPoolCallerSession) PlatformFeeRecipient() (common.Address, error) {
	return _RBFPool.Contract.PlatformFeeRecipient(&_RBFPool.CallOpts)
}

// PlatformOriginationFeeBps is a free data retrieval call binding the contract method 0x99cd3064.
//
// Solidity: function platformOriginationFeeBps() view returns(uint256)
func (_RBFPool *RBFPoolCaller) PlatformOriginationFeeBps(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "platformOriginationFeeBps")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PlatformOriginationFeeBps is a free data retrieval call binding the contract method 0x99cd3064.
//
// Solidity: function platformOriginationFeeBps() view returns(uint256)
func (_RBFPool *RBFPoolSession) PlatformOriginationFeeBps() (*big.Int, error) {
	return _RBFPool.Contract.PlatformOriginationFeeBps(&_RBFPool.CallOpts)
}

// PlatformOriginationFeeBps is a free data retrieval call binding the contract method 0x99cd3064.
//
// Solidity: function platformOriginationFeeBps() view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) PlatformOriginationFeeBps() (*big.Int, error) {
	return _RBFPool.Contract.PlatformOriginationFeeBps(&_RBFPool.CallOpts)
}

// PlatformServicingFeeBps is a free data retrieval call binding the contract method 0xd7e68604.
//
// Solidity: function platformServicingFeeBps() view returns(uint256)
func (_RBFPool *RBFPoolCaller) PlatformServicingFeeBps(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "platformServicingFeeBps")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PlatformServicingFeeBps is a free data retrieval call binding the contract method 0xd7e68604.
//
// Solidity: function platformServicingFeeBps() view returns(uint256)
func (_RBFPool *RBFPoolSession) PlatformServicingFeeBps() (*big.Int, error) {
	return _RBFPool.Contract.PlatformServicingFeeBps(&_RBFPool.CallOpts)
}

// PlatformServicingFeeBps is a free data retrieval call binding the contract method 0xd7e68604.
//
// Solidity: function platformServicingFeeBps() view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) PlatformServicingFeeBps() (*big.Int, error) {
	return _RBFPool.Contract.PlatformServicingFeeBps(&_RBFPool.CallOpts)
}

// RepaymentCap is a free data retrieval call binding the contract method 0x2c52af3d.
//
// Solidity: function repaymentCap() view returns(uint256)
func (_RBFPool *RBFPoolCaller) RepaymentCap(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "repaymentCap")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RepaymentCap is a free data retrieval call binding the contract method 0x2c52af3d.
//
// Solidity: function repaymentCap() view returns(uint256)
func (_RBFPool *RBFPoolSession) RepaymentCap() (*big.Int, error) {
	return _RBFPool.Contract.RepaymentCap(&_RBFPool.CallOpts)
}

// RepaymentCap is a free data retrieval call binding the contract method 0x2c52af3d.
//
// Solidity: function repaymentCap() view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) RepaymentCap() (*big.Int, error) {
	return _RBFPool.Contract.RepaymentCap(&_RBFPool.CallOpts)
}

// RewardDebt is a free data retrieval call binding the contract method 0x5873eb9b.
//
// Solidity: function rewardDebt(address ) view returns(uint256)
func (_RBFPool *RBFPoolCaller) RewardDebt(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "rewardDebt", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RewardDebt is a free data retrieval call binding the contract method 0x5873eb9b.
//
// Solidity: function rewardDebt(address ) view returns(uint256)
func (_RBFPool *RBFPoolSession) RewardDebt(arg0 common.Address) (*big.Int, error) {
	return _RBFPool.Contract.RewardDebt(&_RBFPool.CallOpts, arg0)
}

// RewardDebt is a free data retrieval call binding the contract method 0x5873eb9b.
//
// Solidity: function rewardDebt(address ) view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) RewardDebt(arg0 common.Address) (*big.Int, error) {
	return _RBFPool.Contract.RewardDebt(&_RBFPool.CallOpts, arg0)
}

// Startup is a free data retrieval call binding the contract method 0xb3892c64.
//
// Solidity: function startup() view returns(address)
func (_RBFPool *RBFPoolCaller) Startup(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "startup")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Startup is a free data retrieval call binding the contract method 0xb3892c64.
//
// Solidity: function startup() view returns(address)
func (_RBFPool *RBFPoolSession) Startup() (common.Address, error) {
	return _RBFPool.Contract.Startup(&_RBFPool.CallOpts)
}

// Startup is a free data retrieval call binding the contract method 0xb3892c64.
//
// Solidity: function startup() view returns(address)
func (_RBFPool *RBFPoolCallerSession) Startup() (common.Address, error) {
	return _RBFPool.Contract.Startup(&_RBFPool.CallOpts)
}

// State is a free data retrieval call binding the contract method 0xc19d93fb.
//
// Solidity: function state() view returns(uint8)
func (_RBFPool *RBFPoolCaller) State(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "state")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// State is a free data retrieval call binding the contract method 0xc19d93fb.
//
// Solidity: function state() view returns(uint8)
func (_RBFPool *RBFPoolSession) State() (uint8, error) {
	return _RBFPool.Contract.State(&_RBFPool.CallOpts)
}

// State is a free data retrieval call binding the contract method 0xc19d93fb.
//
// Solidity: function state() view returns(uint8)
func (_RBFPool *RBFPoolCallerSession) State() (uint8, error) {
	return _RBFPool.Contract.State(&_RBFPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_RBFPool *RBFPoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_RBFPool *RBFPoolSession) Symbol() (string, error) {
	return _RBFPool.Contract.Symbol(&_RBFPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_RBFPool *RBFPoolCallerSession) Symbol() (string, error) {
	return _RBFPool.Contract.Symbol(&_RBFPool.CallOpts)
}

// TotalFunded is a free data retrieval call binding the contract method 0xad044f49.
//
// Solidity: function totalFunded() view returns(uint256)
func (_RBFPool *RBFPoolCaller) TotalFunded(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "totalFunded")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalFunded is a free data retrieval call binding the contract method 0xad044f49.
//
// Solidity: function totalFunded() view returns(uint256)
func (_RBFPool *RBFPoolSession) TotalFunded() (*big.Int, error) {
	return _RBFPool.Contract.TotalFunded(&_RBFPool.CallOpts)
}

// TotalFunded is a free data retrieval call binding the contract method 0xad044f49.
//
// Solidity: function totalFunded() view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) TotalFunded() (*big.Int, error) {
	return _RBFPool.Contract.TotalFunded(&_RBFPool.CallOpts)
}

// TotalRepaid is a free data retrieval call binding the contract method 0xa72dad05.
//
// Solidity: function totalRepaid() view returns(uint256)
func (_RBFPool *RBFPoolCaller) TotalRepaid(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "totalRepaid")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalRepaid is a free data retrieval call binding the contract method 0xa72dad05.
//
// Solidity: function totalRepaid() view returns(uint256)
func (_RBFPool *RBFPoolSession) TotalRepaid() (*big.Int, error) {
	return _RBFPool.Contract.TotalRepaid(&_RBFPool.CallOpts)
}

// TotalRepaid is a free data retrieval call binding the contract method 0xa72dad05.
//
// Solidity: function totalRepaid() view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) TotalRepaid() (*big.Int, error) {
	return _RBFPool.Contract.TotalRepaid(&_RBFPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_RBFPool *RBFPoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_RBFPool *RBFPoolSession) TotalSupply() (*big.Int, error) {
	return _RBFPool.Contract.TotalSupply(&_RBFPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) TotalSupply() (*big.Int, error) {
	return _RBFPool.Contract.TotalSupply(&_RBFPool.CallOpts)
}

// UnlockedFunds is a free data retrieval call binding the contract method 0x54c39e32.
//
// Solidity: function unlockedFunds() view returns(uint256)
func (_RBFPool *RBFPoolCaller) UnlockedFunds(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPool.contract.Call(opts, &out, "unlockedFunds")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// UnlockedFunds is a free data retrieval call binding the contract method 0x54c39e32.
//
// Solidity: function unlockedFunds() view returns(uint256)
func (_RBFPool *RBFPoolSession) UnlockedFunds() (*big.Int, error) {
	return _RBFPool.Contract.UnlockedFunds(&_RBFPool.CallOpts)
}

// UnlockedFunds is a free data retrieval call binding the contract method 0x54c39e32.
//
// Solidity: function unlockedFunds() view returns(uint256)
func (_RBFPool *RBFPoolCallerSession) UnlockedFunds() (*big.Int, error) {
	return _RBFPool.Contract.UnlockedFunds(&_RBFPool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_RBFPool *RBFPoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _RBFPool.contract.Transact(opts, "approve", spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_RBFPool *RBFPoolSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _RBFPool.Contract.Approve(&_RBFPool.TransactOpts, spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_RBFPool *RBFPoolTransactorSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _RBFPool.Contract.Approve(&_RBFPool.TransactOpts, spender, value)
}

// ClaimFinalAndBurn is a paid mutator transaction binding the contract method 0x7b006e7e.
//
// Solidity: function claimFinalAndBurn() returns()
func (_RBFPool *RBFPoolTransactor) ClaimFinalAndBurn(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RBFPool.contract.Transact(opts, "claimFinalAndBurn")
}

// ClaimFinalAndBurn is a paid mutator transaction binding the contract method 0x7b006e7e.
//
// Solidity: function claimFinalAndBurn() returns()
func (_RBFPool *RBFPoolSession) ClaimFinalAndBurn() (*types.Transaction, error) {
	return _RBFPool.Contract.ClaimFinalAndBurn(&_RBFPool.TransactOpts)
}

// ClaimFinalAndBurn is a paid mutator transaction binding the contract method 0x7b006e7e.
//
// Solidity: function claimFinalAndBurn() returns()
func (_RBFPool *RBFPoolTransactorSession) ClaimFinalAndBurn() (*types.Transaction, error) {
	return _RBFPool.Contract.ClaimFinalAndBurn(&_RBFPool.TransactOpts)
}

// ClaimRefund is a paid mutator transaction binding the contract method 0xb5545a3c.
//
// Solidity: function claimRefund() returns()
func (_RBFPool *RBFPoolTransactor) ClaimRefund(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RBFPool.contract.Transact(opts, "claimRefund")
}

// ClaimRefund is a paid mutator transaction binding the contract method 0xb5545a3c.
//
// Solidity: function claimRefund() returns()
func (_RBFPool *RBFPoolSession) ClaimRefund() (*types.Transaction, error) {
	return _RBFPool.Contract.ClaimRefund(&_RBFPool.TransactOpts)
}

// ClaimRefund is a paid mutator transaction binding the contract method 0xb5545a3c.
//
// Solidity: function claimRefund() returns()
func (_RBFPool *RBFPoolTransactorSession) ClaimRefund() (*types.Transaction, error) {
	return _RBFPool.Contract.ClaimRefund(&_RBFPool.TransactOpts)
}

// ClaimRoyalty is a paid mutator transaction binding the contract method 0x900e92c4.
//
// Solidity: function claimRoyalty() returns()
func (_RBFPool *RBFPoolTransactor) ClaimRoyalty(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RBFPool.contract.Transact(opts, "claimRoyalty")
}

// ClaimRoyalty is a paid mutator transaction binding the contract method 0x900e92c4.
//
// Solidity: function claimRoyalty() returns()
func (_RBFPool *RBFPoolSession) ClaimRoyalty() (*types.Transaction, error) {
	return _RBFPool.Contract.ClaimRoyalty(&_RBFPool.TransactOpts)
}

// ClaimRoyalty is a paid mutator transaction binding the contract method 0x900e92c4.
//
// Solidity: function claimRoyalty() returns()
func (_RBFPool *RBFPoolTransactorSession) ClaimRoyalty() (*types.Transaction, error) {
	return _RBFPool.Contract.ClaimRoyalty(&_RBFPool.TransactOpts)
}

// DeclareDefault is a paid mutator transaction binding the contract method 0x8a7a2d83.
//
// Solidity: function declareDefault() returns()
func (_RBFPool *RBFPoolTransactor) DeclareDefault(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RBFPool.contract.Transact(opts, "declareDefault")
}

// DeclareDefault is a paid mutator transaction binding the contract method 0x8a7a2d83.
//
// Solidity: function declareDefault() returns()
func (_RBFPool *RBFPoolSession) DeclareDefault() (*types.Transaction, error) {
	return _RBFPool.Contract.DeclareDefault(&_RBFPool.TransactOpts)
}

// DeclareDefault is a paid mutator transaction binding the contract method 0x8a7a2d83.
//
// Solidity: function declareDefault() returns()
func (_RBFPool *RBFPoolTransactorSession) DeclareDefault() (*types.Transaction, error) {
	return _RBFPool.Contract.DeclareDefault(&_RBFPool.TransactOpts)
}

// DepositRoyalty is a paid mutator transaction binding the contract method 0xbaf6e576.
//
// Solidity: function depositRoyalty(uint256 amount) returns()
func (_RBFPool *RBFPoolTransactor) DepositRoyalty(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _RBFPool.contract.Transact(opts, "depositRoyalty", amount)
}

// DepositRoyalty is a paid mutator transaction binding the contract method 0xbaf6e576.
//
// Solidity: function depositRoyalty(uint256 amount) returns()
func (_RBFPool *RBFPoolSession) DepositRoyalty(amount *big.Int) (*types.Transaction, error) {
	return _RBFPool.Contract.DepositRoyalty(&_RBFPool.TransactOpts, amount)
}

// DepositRoyalty is a paid mutator transaction binding the contract method 0xbaf6e576.
//
// Solidity: function depositRoyalty(uint256 amount) returns()
func (_RBFPool *RBFPoolTransactorSession) DepositRoyalty(amount *big.Int) (*types.Transaction, error) {
	return _RBFPool.Contract.DepositRoyalty(&_RBFPool.TransactOpts, amount)
}

// Invest is a paid mutator transaction binding the contract method 0x2afcf480.
//
// Solidity: function invest(uint256 amount) returns()
func (_RBFPool *RBFPoolTransactor) Invest(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _RBFPool.contract.Transact(opts, "invest", amount)
}

// Invest is a paid mutator transaction binding the contract method 0x2afcf480.
//
// Solidity: function invest(uint256 amount) returns()
func (_RBFPool *RBFPoolSession) Invest(amount *big.Int) (*types.Transaction, error) {
	return _RBFPool.Contract.Invest(&_RBFPool.TransactOpts, amount)
}

// Invest is a paid mutator transaction binding the contract method 0x2afcf480.
//
// Solidity: function invest(uint256 amount) returns()
func (_RBFPool *RBFPoolTransactorSession) Invest(amount *big.Int) (*types.Transaction, error) {
	return _RBFPool.Contract.Invest(&_RBFPool.TransactOpts, amount)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RBFPool *RBFPoolTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RBFPool.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RBFPool *RBFPoolSession) RenounceOwnership() (*types.Transaction, error) {
	return _RBFPool.Contract.RenounceOwnership(&_RBFPool.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RBFPool *RBFPoolTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _RBFPool.Contract.RenounceOwnership(&_RBFPool.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_RBFPool *RBFPoolTransactor) Transfer(opts *bind.TransactOpts, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _RBFPool.contract.Transact(opts, "transfer", to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_RBFPool *RBFPoolSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _RBFPool.Contract.Transfer(&_RBFPool.TransactOpts, to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_RBFPool *RBFPoolTransactorSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _RBFPool.Contract.Transfer(&_RBFPool.TransactOpts, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_RBFPool *RBFPoolTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _RBFPool.contract.Transact(opts, "transferFrom", from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_RBFPool *RBFPoolSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _RBFPool.Contract.TransferFrom(&_RBFPool.TransactOpts, from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_RBFPool *RBFPoolTransactorSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _RBFPool.Contract.TransferFrom(&_RBFPool.TransactOpts, from, to, value)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RBFPool *RBFPoolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _RBFPool.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RBFPool *RBFPoolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _RBFPool.Contract.TransferOwnership(&_RBFPool.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RBFPool *RBFPoolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _RBFPool.Contract.TransferOwnership(&_RBFPool.TransactOpts, newOwner)
}

// UnlockTranche is a paid mutator transaction binding the contract method 0x7c2d0774.
//
// Solidity: function unlockTranche(uint256 amount) returns()
func (_RBFPool *RBFPoolTransactor) UnlockTranche(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _RBFPool.contract.Transact(opts, "unlockTranche", amount)
}

// UnlockTranche is a paid mutator transaction binding the contract method 0x7c2d0774.
//
// Solidity: function unlockTranche(uint256 amount) returns()
func (_RBFPool *RBFPoolSession) UnlockTranche(amount *big.Int) (*types.Transaction, error) {
	return _RBFPool.Contract.UnlockTranche(&_RBFPool.TransactOpts, amount)
}

// UnlockTranche is a paid mutator transaction binding the contract method 0x7c2d0774.
//
// Solidity: function unlockTranche(uint256 amount) returns()
func (_RBFPool *RBFPoolTransactorSession) UnlockTranche(amount *big.Int) (*types.Transaction, error) {
	return _RBFPool.Contract.UnlockTranche(&_RBFPool.TransactOpts, amount)
}

// WithdrawUnlockedFunds is a paid mutator transaction binding the contract method 0x7e1b88c9.
//
// Solidity: function withdrawUnlockedFunds() returns()
func (_RBFPool *RBFPoolTransactor) WithdrawUnlockedFunds(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RBFPool.contract.Transact(opts, "withdrawUnlockedFunds")
}

// WithdrawUnlockedFunds is a paid mutator transaction binding the contract method 0x7e1b88c9.
//
// Solidity: function withdrawUnlockedFunds() returns()
func (_RBFPool *RBFPoolSession) WithdrawUnlockedFunds() (*types.Transaction, error) {
	return _RBFPool.Contract.WithdrawUnlockedFunds(&_RBFPool.TransactOpts)
}

// WithdrawUnlockedFunds is a paid mutator transaction binding the contract method 0x7e1b88c9.
//
// Solidity: function withdrawUnlockedFunds() returns()
func (_RBFPool *RBFPoolTransactorSession) WithdrawUnlockedFunds() (*types.Transaction, error) {
	return _RBFPool.Contract.WithdrawUnlockedFunds(&_RBFPool.TransactOpts)
}

// RBFPoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the RBFPool contract.
type RBFPoolApprovalIterator struct {
	Event *RBFPoolApproval // Event containing the contract specifics and raw log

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
func (it *RBFPoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolApproval)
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
		it.Event = new(RBFPoolApproval)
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
func (it *RBFPoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolApproval represents a Approval event raised by the RBFPool contract.
type RBFPoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_RBFPool *RBFPoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*RBFPoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _RBFPool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &RBFPoolApprovalIterator{contract: _RBFPool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_RBFPool *RBFPoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *RBFPoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _RBFPool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolApproval)
				if err := _RBFPool.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_RBFPool *RBFPoolFilterer) ParseApproval(log types.Log) (*RBFPoolApproval, error) {
	event := new(RBFPoolApproval)
	if err := _RBFPool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RBFPoolFinalSettlementClaimedIterator is returned from FilterFinalSettlementClaimed and is used to iterate over the raw logs and unpacked data for FinalSettlementClaimed events raised by the RBFPool contract.
type RBFPoolFinalSettlementClaimedIterator struct {
	Event *RBFPoolFinalSettlementClaimed // Event containing the contract specifics and raw log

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
func (it *RBFPoolFinalSettlementClaimedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolFinalSettlementClaimed)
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
		it.Event = new(RBFPoolFinalSettlementClaimed)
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
func (it *RBFPoolFinalSettlementClaimedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolFinalSettlementClaimedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolFinalSettlementClaimed represents a FinalSettlementClaimed event raised by the RBFPool contract.
type RBFPoolFinalSettlementClaimed struct {
	Investor     common.Address
	TokensBurned *big.Int
	FinalPayout  *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterFinalSettlementClaimed is a free log retrieval operation binding the contract event 0x3f3e864dce82699cafc24ca96c61cdde929a458faba13fd766d9e3d72a37ea81.
//
// Solidity: event FinalSettlementClaimed(address indexed investor, uint256 tokensBurned, uint256 finalPayout)
func (_RBFPool *RBFPoolFilterer) FilterFinalSettlementClaimed(opts *bind.FilterOpts, investor []common.Address) (*RBFPoolFinalSettlementClaimedIterator, error) {

	var investorRule []interface{}
	for _, investorItem := range investor {
		investorRule = append(investorRule, investorItem)
	}

	logs, sub, err := _RBFPool.contract.FilterLogs(opts, "FinalSettlementClaimed", investorRule)
	if err != nil {
		return nil, err
	}
	return &RBFPoolFinalSettlementClaimedIterator{contract: _RBFPool.contract, event: "FinalSettlementClaimed", logs: logs, sub: sub}, nil
}

// WatchFinalSettlementClaimed is a free log subscription operation binding the contract event 0x3f3e864dce82699cafc24ca96c61cdde929a458faba13fd766d9e3d72a37ea81.
//
// Solidity: event FinalSettlementClaimed(address indexed investor, uint256 tokensBurned, uint256 finalPayout)
func (_RBFPool *RBFPoolFilterer) WatchFinalSettlementClaimed(opts *bind.WatchOpts, sink chan<- *RBFPoolFinalSettlementClaimed, investor []common.Address) (event.Subscription, error) {

	var investorRule []interface{}
	for _, investorItem := range investor {
		investorRule = append(investorRule, investorItem)
	}

	logs, sub, err := _RBFPool.contract.WatchLogs(opts, "FinalSettlementClaimed", investorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolFinalSettlementClaimed)
				if err := _RBFPool.contract.UnpackLog(event, "FinalSettlementClaimed", log); err != nil {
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

// ParseFinalSettlementClaimed is a log parse operation binding the contract event 0x3f3e864dce82699cafc24ca96c61cdde929a458faba13fd766d9e3d72a37ea81.
//
// Solidity: event FinalSettlementClaimed(address indexed investor, uint256 tokensBurned, uint256 finalPayout)
func (_RBFPool *RBFPoolFilterer) ParseFinalSettlementClaimed(log types.Log) (*RBFPoolFinalSettlementClaimed, error) {
	event := new(RBFPoolFinalSettlementClaimed)
	if err := _RBFPool.contract.UnpackLog(event, "FinalSettlementClaimed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RBFPoolFundedIterator is returned from FilterFunded and is used to iterate over the raw logs and unpacked data for Funded events raised by the RBFPool contract.
type RBFPoolFundedIterator struct {
	Event *RBFPoolFunded // Event containing the contract specifics and raw log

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
func (it *RBFPoolFundedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolFunded)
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
		it.Event = new(RBFPoolFunded)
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
func (it *RBFPoolFundedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolFundedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolFunded represents a Funded event raised by the RBFPool contract.
type RBFPoolFunded struct {
	Investor common.Address
	Amount   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterFunded is a free log retrieval operation binding the contract event 0x5af8184bef8e4b45eb9f6ed7734d04da38ced226495548f46e0c8ff8d7d9a524.
//
// Solidity: event Funded(address indexed investor, uint256 amount)
func (_RBFPool *RBFPoolFilterer) FilterFunded(opts *bind.FilterOpts, investor []common.Address) (*RBFPoolFundedIterator, error) {

	var investorRule []interface{}
	for _, investorItem := range investor {
		investorRule = append(investorRule, investorItem)
	}

	logs, sub, err := _RBFPool.contract.FilterLogs(opts, "Funded", investorRule)
	if err != nil {
		return nil, err
	}
	return &RBFPoolFundedIterator{contract: _RBFPool.contract, event: "Funded", logs: logs, sub: sub}, nil
}

// WatchFunded is a free log subscription operation binding the contract event 0x5af8184bef8e4b45eb9f6ed7734d04da38ced226495548f46e0c8ff8d7d9a524.
//
// Solidity: event Funded(address indexed investor, uint256 amount)
func (_RBFPool *RBFPoolFilterer) WatchFunded(opts *bind.WatchOpts, sink chan<- *RBFPoolFunded, investor []common.Address) (event.Subscription, error) {

	var investorRule []interface{}
	for _, investorItem := range investor {
		investorRule = append(investorRule, investorItem)
	}

	logs, sub, err := _RBFPool.contract.WatchLogs(opts, "Funded", investorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolFunded)
				if err := _RBFPool.contract.UnpackLog(event, "Funded", log); err != nil {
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

// ParseFunded is a log parse operation binding the contract event 0x5af8184bef8e4b45eb9f6ed7734d04da38ced226495548f46e0c8ff8d7d9a524.
//
// Solidity: event Funded(address indexed investor, uint256 amount)
func (_RBFPool *RBFPoolFilterer) ParseFunded(log types.Log) (*RBFPoolFunded, error) {
	event := new(RBFPoolFunded)
	if err := _RBFPool.contract.UnpackLog(event, "Funded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RBFPoolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the RBFPool contract.
type RBFPoolOwnershipTransferredIterator struct {
	Event *RBFPoolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *RBFPoolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolOwnershipTransferred)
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
		it.Event = new(RBFPoolOwnershipTransferred)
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
func (it *RBFPoolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolOwnershipTransferred represents a OwnershipTransferred event raised by the RBFPool contract.
type RBFPoolOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_RBFPool *RBFPoolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*RBFPoolOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _RBFPool.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &RBFPoolOwnershipTransferredIterator{contract: _RBFPool.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_RBFPool *RBFPoolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *RBFPoolOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _RBFPool.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolOwnershipTransferred)
				if err := _RBFPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_RBFPool *RBFPoolFilterer) ParseOwnershipTransferred(log types.Log) (*RBFPoolOwnershipTransferred, error) {
	event := new(RBFPoolOwnershipTransferred)
	if err := _RBFPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RBFPoolPoolActivatedIterator is returned from FilterPoolActivated and is used to iterate over the raw logs and unpacked data for PoolActivated events raised by the RBFPool contract.
type RBFPoolPoolActivatedIterator struct {
	Event *RBFPoolPoolActivated // Event containing the contract specifics and raw log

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
func (it *RBFPoolPoolActivatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolPoolActivated)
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
		it.Event = new(RBFPoolPoolActivated)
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
func (it *RBFPoolPoolActivatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolPoolActivatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolPoolActivated represents a PoolActivated event raised by the RBFPool contract.
type RBFPoolPoolActivated struct {
	NetStartupFunds *big.Int
	PlatformFee     *big.Int
	DefaultFundFee  *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterPoolActivated is a free log retrieval operation binding the contract event 0x73d8f28294a1c774ed11c4c1e4ca8522c1e2be255567c8573cc4c428d216952a.
//
// Solidity: event PoolActivated(uint256 netStartupFunds, uint256 platformFee, uint256 defaultFundFee)
func (_RBFPool *RBFPoolFilterer) FilterPoolActivated(opts *bind.FilterOpts) (*RBFPoolPoolActivatedIterator, error) {

	logs, sub, err := _RBFPool.contract.FilterLogs(opts, "PoolActivated")
	if err != nil {
		return nil, err
	}
	return &RBFPoolPoolActivatedIterator{contract: _RBFPool.contract, event: "PoolActivated", logs: logs, sub: sub}, nil
}

// WatchPoolActivated is a free log subscription operation binding the contract event 0x73d8f28294a1c774ed11c4c1e4ca8522c1e2be255567c8573cc4c428d216952a.
//
// Solidity: event PoolActivated(uint256 netStartupFunds, uint256 platformFee, uint256 defaultFundFee)
func (_RBFPool *RBFPoolFilterer) WatchPoolActivated(opts *bind.WatchOpts, sink chan<- *RBFPoolPoolActivated) (event.Subscription, error) {

	logs, sub, err := _RBFPool.contract.WatchLogs(opts, "PoolActivated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolPoolActivated)
				if err := _RBFPool.contract.UnpackLog(event, "PoolActivated", log); err != nil {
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

// ParsePoolActivated is a log parse operation binding the contract event 0x73d8f28294a1c774ed11c4c1e4ca8522c1e2be255567c8573cc4c428d216952a.
//
// Solidity: event PoolActivated(uint256 netStartupFunds, uint256 platformFee, uint256 defaultFundFee)
func (_RBFPool *RBFPoolFilterer) ParsePoolActivated(log types.Log) (*RBFPoolPoolActivated, error) {
	event := new(RBFPoolPoolActivated)
	if err := _RBFPool.contract.UnpackLog(event, "PoolActivated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RBFPoolPoolCompletedIterator is returned from FilterPoolCompleted and is used to iterate over the raw logs and unpacked data for PoolCompleted events raised by the RBFPool contract.
type RBFPoolPoolCompletedIterator struct {
	Event *RBFPoolPoolCompleted // Event containing the contract specifics and raw log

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
func (it *RBFPoolPoolCompletedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolPoolCompleted)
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
		it.Event = new(RBFPoolPoolCompleted)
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
func (it *RBFPoolPoolCompletedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolPoolCompletedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolPoolCompleted represents a PoolCompleted event raised by the RBFPool contract.
type RBFPoolPoolCompleted struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPoolCompleted is a free log retrieval operation binding the contract event 0xcd69fa9896c4546b6ceac642f9fc45bf9603651c212d512911d735dc97f99f72.
//
// Solidity: event PoolCompleted()
func (_RBFPool *RBFPoolFilterer) FilterPoolCompleted(opts *bind.FilterOpts) (*RBFPoolPoolCompletedIterator, error) {

	logs, sub, err := _RBFPool.contract.FilterLogs(opts, "PoolCompleted")
	if err != nil {
		return nil, err
	}
	return &RBFPoolPoolCompletedIterator{contract: _RBFPool.contract, event: "PoolCompleted", logs: logs, sub: sub}, nil
}

// WatchPoolCompleted is a free log subscription operation binding the contract event 0xcd69fa9896c4546b6ceac642f9fc45bf9603651c212d512911d735dc97f99f72.
//
// Solidity: event PoolCompleted()
func (_RBFPool *RBFPoolFilterer) WatchPoolCompleted(opts *bind.WatchOpts, sink chan<- *RBFPoolPoolCompleted) (event.Subscription, error) {

	logs, sub, err := _RBFPool.contract.WatchLogs(opts, "PoolCompleted")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolPoolCompleted)
				if err := _RBFPool.contract.UnpackLog(event, "PoolCompleted", log); err != nil {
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

// ParsePoolCompleted is a log parse operation binding the contract event 0xcd69fa9896c4546b6ceac642f9fc45bf9603651c212d512911d735dc97f99f72.
//
// Solidity: event PoolCompleted()
func (_RBFPool *RBFPoolFilterer) ParsePoolCompleted(log types.Log) (*RBFPoolPoolCompleted, error) {
	event := new(RBFPoolPoolCompleted)
	if err := _RBFPool.contract.UnpackLog(event, "PoolCompleted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RBFPoolPoolDeclaredDefaultIterator is returned from FilterPoolDeclaredDefault and is used to iterate over the raw logs and unpacked data for PoolDeclaredDefault events raised by the RBFPool contract.
type RBFPoolPoolDeclaredDefaultIterator struct {
	Event *RBFPoolPoolDeclaredDefault // Event containing the contract specifics and raw log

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
func (it *RBFPoolPoolDeclaredDefaultIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolPoolDeclaredDefault)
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
		it.Event = new(RBFPoolPoolDeclaredDefault)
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
func (it *RBFPoolPoolDeclaredDefaultIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolPoolDeclaredDefaultIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolPoolDeclaredDefault represents a PoolDeclaredDefault event raised by the RBFPool contract.
type RBFPoolPoolDeclaredDefault struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPoolDeclaredDefault is a free log retrieval operation binding the contract event 0xdb4424b9c47ae748028452756c86effc99ba5272914948f9eb1084ca5969c359.
//
// Solidity: event PoolDeclaredDefault()
func (_RBFPool *RBFPoolFilterer) FilterPoolDeclaredDefault(opts *bind.FilterOpts) (*RBFPoolPoolDeclaredDefaultIterator, error) {

	logs, sub, err := _RBFPool.contract.FilterLogs(opts, "PoolDeclaredDefault")
	if err != nil {
		return nil, err
	}
	return &RBFPoolPoolDeclaredDefaultIterator{contract: _RBFPool.contract, event: "PoolDeclaredDefault", logs: logs, sub: sub}, nil
}

// WatchPoolDeclaredDefault is a free log subscription operation binding the contract event 0xdb4424b9c47ae748028452756c86effc99ba5272914948f9eb1084ca5969c359.
//
// Solidity: event PoolDeclaredDefault()
func (_RBFPool *RBFPoolFilterer) WatchPoolDeclaredDefault(opts *bind.WatchOpts, sink chan<- *RBFPoolPoolDeclaredDefault) (event.Subscription, error) {

	logs, sub, err := _RBFPool.contract.WatchLogs(opts, "PoolDeclaredDefault")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolPoolDeclaredDefault)
				if err := _RBFPool.contract.UnpackLog(event, "PoolDeclaredDefault", log); err != nil {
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

// ParsePoolDeclaredDefault is a log parse operation binding the contract event 0xdb4424b9c47ae748028452756c86effc99ba5272914948f9eb1084ca5969c359.
//
// Solidity: event PoolDeclaredDefault()
func (_RBFPool *RBFPoolFilterer) ParsePoolDeclaredDefault(log types.Log) (*RBFPoolPoolDeclaredDefault, error) {
	event := new(RBFPoolPoolDeclaredDefault)
	if err := _RBFPool.contract.UnpackLog(event, "PoolDeclaredDefault", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RBFPoolRefundClaimedIterator is returned from FilterRefundClaimed and is used to iterate over the raw logs and unpacked data for RefundClaimed events raised by the RBFPool contract.
type RBFPoolRefundClaimedIterator struct {
	Event *RBFPoolRefundClaimed // Event containing the contract specifics and raw log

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
func (it *RBFPoolRefundClaimedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolRefundClaimed)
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
		it.Event = new(RBFPoolRefundClaimed)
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
func (it *RBFPoolRefundClaimedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolRefundClaimedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolRefundClaimed represents a RefundClaimed event raised by the RBFPool contract.
type RBFPoolRefundClaimed struct {
	Investor common.Address
	Amount   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterRefundClaimed is a free log retrieval operation binding the contract event 0x358fe4192934d3bf28ae181feda1f4bd08ca67f5e2fad55582cce5eb67304ae9.
//
// Solidity: event RefundClaimed(address indexed investor, uint256 amount)
func (_RBFPool *RBFPoolFilterer) FilterRefundClaimed(opts *bind.FilterOpts, investor []common.Address) (*RBFPoolRefundClaimedIterator, error) {

	var investorRule []interface{}
	for _, investorItem := range investor {
		investorRule = append(investorRule, investorItem)
	}

	logs, sub, err := _RBFPool.contract.FilterLogs(opts, "RefundClaimed", investorRule)
	if err != nil {
		return nil, err
	}
	return &RBFPoolRefundClaimedIterator{contract: _RBFPool.contract, event: "RefundClaimed", logs: logs, sub: sub}, nil
}

// WatchRefundClaimed is a free log subscription operation binding the contract event 0x358fe4192934d3bf28ae181feda1f4bd08ca67f5e2fad55582cce5eb67304ae9.
//
// Solidity: event RefundClaimed(address indexed investor, uint256 amount)
func (_RBFPool *RBFPoolFilterer) WatchRefundClaimed(opts *bind.WatchOpts, sink chan<- *RBFPoolRefundClaimed, investor []common.Address) (event.Subscription, error) {

	var investorRule []interface{}
	for _, investorItem := range investor {
		investorRule = append(investorRule, investorItem)
	}

	logs, sub, err := _RBFPool.contract.WatchLogs(opts, "RefundClaimed", investorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolRefundClaimed)
				if err := _RBFPool.contract.UnpackLog(event, "RefundClaimed", log); err != nil {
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

// ParseRefundClaimed is a log parse operation binding the contract event 0x358fe4192934d3bf28ae181feda1f4bd08ca67f5e2fad55582cce5eb67304ae9.
//
// Solidity: event RefundClaimed(address indexed investor, uint256 amount)
func (_RBFPool *RBFPoolFilterer) ParseRefundClaimed(log types.Log) (*RBFPoolRefundClaimed, error) {
	event := new(RBFPoolRefundClaimed)
	if err := _RBFPool.contract.UnpackLog(event, "RefundClaimed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RBFPoolRoyaltyClaimedIterator is returned from FilterRoyaltyClaimed and is used to iterate over the raw logs and unpacked data for RoyaltyClaimed events raised by the RBFPool contract.
type RBFPoolRoyaltyClaimedIterator struct {
	Event *RBFPoolRoyaltyClaimed // Event containing the contract specifics and raw log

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
func (it *RBFPoolRoyaltyClaimedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolRoyaltyClaimed)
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
		it.Event = new(RBFPoolRoyaltyClaimed)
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
func (it *RBFPoolRoyaltyClaimedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolRoyaltyClaimedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolRoyaltyClaimed represents a RoyaltyClaimed event raised by the RBFPool contract.
type RBFPoolRoyaltyClaimed struct {
	Investor common.Address
	Amount   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterRoyaltyClaimed is a free log retrieval operation binding the contract event 0x4dde06d146f45c5901140b17cd6e3c65b3767f374b735f91bdf1bcff9e649c7a.
//
// Solidity: event RoyaltyClaimed(address indexed investor, uint256 amount)
func (_RBFPool *RBFPoolFilterer) FilterRoyaltyClaimed(opts *bind.FilterOpts, investor []common.Address) (*RBFPoolRoyaltyClaimedIterator, error) {

	var investorRule []interface{}
	for _, investorItem := range investor {
		investorRule = append(investorRule, investorItem)
	}

	logs, sub, err := _RBFPool.contract.FilterLogs(opts, "RoyaltyClaimed", investorRule)
	if err != nil {
		return nil, err
	}
	return &RBFPoolRoyaltyClaimedIterator{contract: _RBFPool.contract, event: "RoyaltyClaimed", logs: logs, sub: sub}, nil
}

// WatchRoyaltyClaimed is a free log subscription operation binding the contract event 0x4dde06d146f45c5901140b17cd6e3c65b3767f374b735f91bdf1bcff9e649c7a.
//
// Solidity: event RoyaltyClaimed(address indexed investor, uint256 amount)
func (_RBFPool *RBFPoolFilterer) WatchRoyaltyClaimed(opts *bind.WatchOpts, sink chan<- *RBFPoolRoyaltyClaimed, investor []common.Address) (event.Subscription, error) {

	var investorRule []interface{}
	for _, investorItem := range investor {
		investorRule = append(investorRule, investorItem)
	}

	logs, sub, err := _RBFPool.contract.WatchLogs(opts, "RoyaltyClaimed", investorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolRoyaltyClaimed)
				if err := _RBFPool.contract.UnpackLog(event, "RoyaltyClaimed", log); err != nil {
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

// ParseRoyaltyClaimed is a log parse operation binding the contract event 0x4dde06d146f45c5901140b17cd6e3c65b3767f374b735f91bdf1bcff9e649c7a.
//
// Solidity: event RoyaltyClaimed(address indexed investor, uint256 amount)
func (_RBFPool *RBFPoolFilterer) ParseRoyaltyClaimed(log types.Log) (*RBFPoolRoyaltyClaimed, error) {
	event := new(RBFPoolRoyaltyClaimed)
	if err := _RBFPool.contract.UnpackLog(event, "RoyaltyClaimed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RBFPoolRoyaltyDepositedIterator is returned from FilterRoyaltyDeposited and is used to iterate over the raw logs and unpacked data for RoyaltyDeposited events raised by the RBFPool contract.
type RBFPoolRoyaltyDepositedIterator struct {
	Event *RBFPoolRoyaltyDeposited // Event containing the contract specifics and raw log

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
func (it *RBFPoolRoyaltyDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolRoyaltyDeposited)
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
		it.Event = new(RBFPoolRoyaltyDeposited)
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
func (it *RBFPoolRoyaltyDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolRoyaltyDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolRoyaltyDeposited represents a RoyaltyDeposited event raised by the RBFPool contract.
type RBFPoolRoyaltyDeposited struct {
	GrossAmount *big.Int
	NetRoyalty  *big.Int
	FeeDeducted *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRoyaltyDeposited is a free log retrieval operation binding the contract event 0x714fe738f9fe74ba87cf3aa59d2ae734a798ea0588da001326e363adc0e4ab51.
//
// Solidity: event RoyaltyDeposited(uint256 grossAmount, uint256 netRoyalty, uint256 feeDeducted)
func (_RBFPool *RBFPoolFilterer) FilterRoyaltyDeposited(opts *bind.FilterOpts) (*RBFPoolRoyaltyDepositedIterator, error) {

	logs, sub, err := _RBFPool.contract.FilterLogs(opts, "RoyaltyDeposited")
	if err != nil {
		return nil, err
	}
	return &RBFPoolRoyaltyDepositedIterator{contract: _RBFPool.contract, event: "RoyaltyDeposited", logs: logs, sub: sub}, nil
}

// WatchRoyaltyDeposited is a free log subscription operation binding the contract event 0x714fe738f9fe74ba87cf3aa59d2ae734a798ea0588da001326e363adc0e4ab51.
//
// Solidity: event RoyaltyDeposited(uint256 grossAmount, uint256 netRoyalty, uint256 feeDeducted)
func (_RBFPool *RBFPoolFilterer) WatchRoyaltyDeposited(opts *bind.WatchOpts, sink chan<- *RBFPoolRoyaltyDeposited) (event.Subscription, error) {

	logs, sub, err := _RBFPool.contract.WatchLogs(opts, "RoyaltyDeposited")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolRoyaltyDeposited)
				if err := _RBFPool.contract.UnpackLog(event, "RoyaltyDeposited", log); err != nil {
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

// ParseRoyaltyDeposited is a log parse operation binding the contract event 0x714fe738f9fe74ba87cf3aa59d2ae734a798ea0588da001326e363adc0e4ab51.
//
// Solidity: event RoyaltyDeposited(uint256 grossAmount, uint256 netRoyalty, uint256 feeDeducted)
func (_RBFPool *RBFPoolFilterer) ParseRoyaltyDeposited(log types.Log) (*RBFPoolRoyaltyDeposited, error) {
	event := new(RBFPoolRoyaltyDeposited)
	if err := _RBFPool.contract.UnpackLog(event, "RoyaltyDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RBFPoolStartupWithdrawnIterator is returned from FilterStartupWithdrawn and is used to iterate over the raw logs and unpacked data for StartupWithdrawn events raised by the RBFPool contract.
type RBFPoolStartupWithdrawnIterator struct {
	Event *RBFPoolStartupWithdrawn // Event containing the contract specifics and raw log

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
func (it *RBFPoolStartupWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolStartupWithdrawn)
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
		it.Event = new(RBFPoolStartupWithdrawn)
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
func (it *RBFPoolStartupWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolStartupWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolStartupWithdrawn represents a StartupWithdrawn event raised by the RBFPool contract.
type RBFPoolStartupWithdrawn struct {
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterStartupWithdrawn is a free log retrieval operation binding the contract event 0x12fc18e82ece000a02d7c5fe7ce607d8a8fc1df11add3b007c5b2280603789d4.
//
// Solidity: event StartupWithdrawn(uint256 amount)
func (_RBFPool *RBFPoolFilterer) FilterStartupWithdrawn(opts *bind.FilterOpts) (*RBFPoolStartupWithdrawnIterator, error) {

	logs, sub, err := _RBFPool.contract.FilterLogs(opts, "StartupWithdrawn")
	if err != nil {
		return nil, err
	}
	return &RBFPoolStartupWithdrawnIterator{contract: _RBFPool.contract, event: "StartupWithdrawn", logs: logs, sub: sub}, nil
}

// WatchStartupWithdrawn is a free log subscription operation binding the contract event 0x12fc18e82ece000a02d7c5fe7ce607d8a8fc1df11add3b007c5b2280603789d4.
//
// Solidity: event StartupWithdrawn(uint256 amount)
func (_RBFPool *RBFPoolFilterer) WatchStartupWithdrawn(opts *bind.WatchOpts, sink chan<- *RBFPoolStartupWithdrawn) (event.Subscription, error) {

	logs, sub, err := _RBFPool.contract.WatchLogs(opts, "StartupWithdrawn")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolStartupWithdrawn)
				if err := _RBFPool.contract.UnpackLog(event, "StartupWithdrawn", log); err != nil {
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

// ParseStartupWithdrawn is a log parse operation binding the contract event 0x12fc18e82ece000a02d7c5fe7ce607d8a8fc1df11add3b007c5b2280603789d4.
//
// Solidity: event StartupWithdrawn(uint256 amount)
func (_RBFPool *RBFPoolFilterer) ParseStartupWithdrawn(log types.Log) (*RBFPoolStartupWithdrawn, error) {
	event := new(RBFPoolStartupWithdrawn)
	if err := _RBFPool.contract.UnpackLog(event, "StartupWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RBFPoolTrancheUnlockedIterator is returned from FilterTrancheUnlocked and is used to iterate over the raw logs and unpacked data for TrancheUnlocked events raised by the RBFPool contract.
type RBFPoolTrancheUnlockedIterator struct {
	Event *RBFPoolTrancheUnlocked // Event containing the contract specifics and raw log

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
func (it *RBFPoolTrancheUnlockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolTrancheUnlocked)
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
		it.Event = new(RBFPoolTrancheUnlocked)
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
func (it *RBFPoolTrancheUnlockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolTrancheUnlockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolTrancheUnlocked represents a TrancheUnlocked event raised by the RBFPool contract.
type RBFPoolTrancheUnlocked struct {
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTrancheUnlocked is a free log retrieval operation binding the contract event 0xc1fa8e88841fa38aed8218549bd24903570c58976a974eb8b3329e98a92a9c3c.
//
// Solidity: event TrancheUnlocked(uint256 amount)
func (_RBFPool *RBFPoolFilterer) FilterTrancheUnlocked(opts *bind.FilterOpts) (*RBFPoolTrancheUnlockedIterator, error) {

	logs, sub, err := _RBFPool.contract.FilterLogs(opts, "TrancheUnlocked")
	if err != nil {
		return nil, err
	}
	return &RBFPoolTrancheUnlockedIterator{contract: _RBFPool.contract, event: "TrancheUnlocked", logs: logs, sub: sub}, nil
}

// WatchTrancheUnlocked is a free log subscription operation binding the contract event 0xc1fa8e88841fa38aed8218549bd24903570c58976a974eb8b3329e98a92a9c3c.
//
// Solidity: event TrancheUnlocked(uint256 amount)
func (_RBFPool *RBFPoolFilterer) WatchTrancheUnlocked(opts *bind.WatchOpts, sink chan<- *RBFPoolTrancheUnlocked) (event.Subscription, error) {

	logs, sub, err := _RBFPool.contract.WatchLogs(opts, "TrancheUnlocked")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolTrancheUnlocked)
				if err := _RBFPool.contract.UnpackLog(event, "TrancheUnlocked", log); err != nil {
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

// ParseTrancheUnlocked is a log parse operation binding the contract event 0xc1fa8e88841fa38aed8218549bd24903570c58976a974eb8b3329e98a92a9c3c.
//
// Solidity: event TrancheUnlocked(uint256 amount)
func (_RBFPool *RBFPoolFilterer) ParseTrancheUnlocked(log types.Log) (*RBFPoolTrancheUnlocked, error) {
	event := new(RBFPoolTrancheUnlocked)
	if err := _RBFPool.contract.UnpackLog(event, "TrancheUnlocked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RBFPoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the RBFPool contract.
type RBFPoolTransferIterator struct {
	Event *RBFPoolTransfer // Event containing the contract specifics and raw log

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
func (it *RBFPoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolTransfer)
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
		it.Event = new(RBFPoolTransfer)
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
func (it *RBFPoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolTransfer represents a Transfer event raised by the RBFPool contract.
type RBFPoolTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_RBFPool *RBFPoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*RBFPoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _RBFPool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &RBFPoolTransferIterator{contract: _RBFPool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_RBFPool *RBFPoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *RBFPoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _RBFPool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolTransfer)
				if err := _RBFPool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_RBFPool *RBFPoolFilterer) ParseTransfer(log types.Log) (*RBFPoolTransfer, error) {
	event := new(RBFPoolTransfer)
	if err := _RBFPool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
