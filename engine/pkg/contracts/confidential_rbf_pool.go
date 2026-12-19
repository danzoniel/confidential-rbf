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

// ConfidentialRBFPoolMetaData contains all meta data concerning the ConfidentialRBFPool contract.
var ConfidentialRBFPoolMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"_cUSDC\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_startup\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_platformAdmin\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_platformFeeRecipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_fundingGoal\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_revenueShareBps\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_platformOriginationFeeBps\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_platformServicingFeeBps\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"BPS_DENOMINATOR\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"MAX_INVESTORS\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"REPAYMENT_MULTIPLIER_BPS\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"activatePool\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"cUSDC\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC7984\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"claimYield\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"completePool\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"confidentialProtocolId\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"depositRevenue\",\"inputs\":[{\"name\":\"encryptedRevenue\",\"type\":\"bytes32\",\"internalType\":\"externalEuint64\"},{\"name\":\"inputProof\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"fundingGoal\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getMyPosition\",\"inputs\":[{\"name\":\"investor\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"principal\",\"type\":\"bytes32\",\"internalType\":\"euint64\"},{\"name\":\"capAmount\",\"type\":\"bytes32\",\"internalType\":\"euint64\"},{\"name\":\"claimableYield\",\"type\":\"bytes32\",\"internalType\":\"euint64\"},{\"name\":\"claimedYield\",\"type\":\"bytes32\",\"internalType\":\"euint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getPoolTotals\",\"inputs\":[],\"outputs\":[{\"name\":\"totalPrincipal\",\"type\":\"bytes32\",\"internalType\":\"euint64\"},{\"name\":\"totalRepaid\",\"type\":\"bytes32\",\"internalType\":\"euint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"invest\",\"inputs\":[{\"name\":\"encryptedAmount\",\"type\":\"bytes32\",\"internalType\":\"externalEuint64\"},{\"name\":\"inputProof\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"oracle\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"platformFeeRecipient\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"platformOriginationFeeBps\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"platformServicingFeeBps\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revenueShareBps\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"startup\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"state\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"enumConfidentialRBFPool.PoolState\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Invested\",\"inputs\":[{\"name\":\"investor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PoolActivated\",\"inputs\":[],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PoolCompleted\",\"inputs\":[],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RevenueDeposited\",\"inputs\":[{\"name\":\"depositor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"YieldClaimed\",\"inputs\":[{\"name\":\"investor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ReentrancyGuardReentrantCall\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SenderNotAllowedToUseHandle\",\"inputs\":[{\"name\":\"handle\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"sender\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ZamaProtocolUnsupported\",\"inputs\":[]}]",
}

// ConfidentialRBFPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use ConfidentialRBFPoolMetaData.ABI instead.
var ConfidentialRBFPoolABI = ConfidentialRBFPoolMetaData.ABI

// ConfidentialRBFPool is an auto generated Go binding around an Ethereum contract.
type ConfidentialRBFPool struct {
	ConfidentialRBFPoolCaller     // Read-only binding to the contract
	ConfidentialRBFPoolTransactor // Write-only binding to the contract
	ConfidentialRBFPoolFilterer   // Log filterer for contract events
}

// ConfidentialRBFPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type ConfidentialRBFPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ConfidentialRBFPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ConfidentialRBFPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ConfidentialRBFPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ConfidentialRBFPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ConfidentialRBFPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ConfidentialRBFPoolSession struct {
	Contract     *ConfidentialRBFPool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// ConfidentialRBFPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ConfidentialRBFPoolCallerSession struct {
	Contract *ConfidentialRBFPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// ConfidentialRBFPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ConfidentialRBFPoolTransactorSession struct {
	Contract     *ConfidentialRBFPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// ConfidentialRBFPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type ConfidentialRBFPoolRaw struct {
	Contract *ConfidentialRBFPool // Generic contract binding to access the raw methods on
}

// ConfidentialRBFPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ConfidentialRBFPoolCallerRaw struct {
	Contract *ConfidentialRBFPoolCaller // Generic read-only contract binding to access the raw methods on
}

// ConfidentialRBFPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ConfidentialRBFPoolTransactorRaw struct {
	Contract *ConfidentialRBFPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewConfidentialRBFPool creates a new instance of ConfidentialRBFPool, bound to a specific deployed contract.
func NewConfidentialRBFPool(address common.Address, backend bind.ContractBackend) (*ConfidentialRBFPool, error) {
	contract, err := bindConfidentialRBFPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ConfidentialRBFPool{ConfidentialRBFPoolCaller: ConfidentialRBFPoolCaller{contract: contract}, ConfidentialRBFPoolTransactor: ConfidentialRBFPoolTransactor{contract: contract}, ConfidentialRBFPoolFilterer: ConfidentialRBFPoolFilterer{contract: contract}}, nil
}

// NewConfidentialRBFPoolCaller creates a new read-only instance of ConfidentialRBFPool, bound to a specific deployed contract.
func NewConfidentialRBFPoolCaller(address common.Address, caller bind.ContractCaller) (*ConfidentialRBFPoolCaller, error) {
	contract, err := bindConfidentialRBFPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ConfidentialRBFPoolCaller{contract: contract}, nil
}

// NewConfidentialRBFPoolTransactor creates a new write-only instance of ConfidentialRBFPool, bound to a specific deployed contract.
func NewConfidentialRBFPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*ConfidentialRBFPoolTransactor, error) {
	contract, err := bindConfidentialRBFPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ConfidentialRBFPoolTransactor{contract: contract}, nil
}

// NewConfidentialRBFPoolFilterer creates a new log filterer instance of ConfidentialRBFPool, bound to a specific deployed contract.
func NewConfidentialRBFPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*ConfidentialRBFPoolFilterer, error) {
	contract, err := bindConfidentialRBFPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ConfidentialRBFPoolFilterer{contract: contract}, nil
}

// bindConfidentialRBFPool binds a generic wrapper to an already deployed contract.
func bindConfidentialRBFPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ConfidentialRBFPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ConfidentialRBFPool *ConfidentialRBFPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ConfidentialRBFPool.Contract.ConfidentialRBFPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ConfidentialRBFPool *ConfidentialRBFPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.ConfidentialRBFPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ConfidentialRBFPool *ConfidentialRBFPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.ConfidentialRBFPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ConfidentialRBFPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.contract.Transact(opts, method, params...)
}

// BPSDENOMINATOR is a free data retrieval call binding the contract method 0xe1a45218.
//
// Solidity: function BPS_DENOMINATOR() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) BPSDENOMINATOR(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "BPS_DENOMINATOR")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// BPSDENOMINATOR is a free data retrieval call binding the contract method 0xe1a45218.
//
// Solidity: function BPS_DENOMINATOR() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) BPSDENOMINATOR() (uint64, error) {
	return _ConfidentialRBFPool.Contract.BPSDENOMINATOR(&_ConfidentialRBFPool.CallOpts)
}

// BPSDENOMINATOR is a free data retrieval call binding the contract method 0xe1a45218.
//
// Solidity: function BPS_DENOMINATOR() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) BPSDENOMINATOR() (uint64, error) {
	return _ConfidentialRBFPool.Contract.BPSDENOMINATOR(&_ConfidentialRBFPool.CallOpts)
}

// MAXINVESTORS is a free data retrieval call binding the contract method 0x6a34480b.
//
// Solidity: function MAX_INVESTORS() view returns(uint256)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) MAXINVESTORS(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "MAX_INVESTORS")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXINVESTORS is a free data retrieval call binding the contract method 0x6a34480b.
//
// Solidity: function MAX_INVESTORS() view returns(uint256)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) MAXINVESTORS() (*big.Int, error) {
	return _ConfidentialRBFPool.Contract.MAXINVESTORS(&_ConfidentialRBFPool.CallOpts)
}

// MAXINVESTORS is a free data retrieval call binding the contract method 0x6a34480b.
//
// Solidity: function MAX_INVESTORS() view returns(uint256)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) MAXINVESTORS() (*big.Int, error) {
	return _ConfidentialRBFPool.Contract.MAXINVESTORS(&_ConfidentialRBFPool.CallOpts)
}

// REPAYMENTMULTIPLIERBPS is a free data retrieval call binding the contract method 0x3db9ccce.
//
// Solidity: function REPAYMENT_MULTIPLIER_BPS() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) REPAYMENTMULTIPLIERBPS(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "REPAYMENT_MULTIPLIER_BPS")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// REPAYMENTMULTIPLIERBPS is a free data retrieval call binding the contract method 0x3db9ccce.
//
// Solidity: function REPAYMENT_MULTIPLIER_BPS() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) REPAYMENTMULTIPLIERBPS() (uint64, error) {
	return _ConfidentialRBFPool.Contract.REPAYMENTMULTIPLIERBPS(&_ConfidentialRBFPool.CallOpts)
}

// REPAYMENTMULTIPLIERBPS is a free data retrieval call binding the contract method 0x3db9ccce.
//
// Solidity: function REPAYMENT_MULTIPLIER_BPS() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) REPAYMENTMULTIPLIERBPS() (uint64, error) {
	return _ConfidentialRBFPool.Contract.REPAYMENTMULTIPLIERBPS(&_ConfidentialRBFPool.CallOpts)
}

// CUSDC is a free data retrieval call binding the contract method 0xce347a3e.
//
// Solidity: function cUSDC() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) CUSDC(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "cUSDC")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// CUSDC is a free data retrieval call binding the contract method 0xce347a3e.
//
// Solidity: function cUSDC() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) CUSDC() (common.Address, error) {
	return _ConfidentialRBFPool.Contract.CUSDC(&_ConfidentialRBFPool.CallOpts)
}

// CUSDC is a free data retrieval call binding the contract method 0xce347a3e.
//
// Solidity: function cUSDC() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) CUSDC() (common.Address, error) {
	return _ConfidentialRBFPool.Contract.CUSDC(&_ConfidentialRBFPool.CallOpts)
}

// ConfidentialProtocolId is a free data retrieval call binding the contract method 0x8927b030.
//
// Solidity: function confidentialProtocolId() view returns(uint256)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) ConfidentialProtocolId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "confidentialProtocolId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ConfidentialProtocolId is a free data retrieval call binding the contract method 0x8927b030.
//
// Solidity: function confidentialProtocolId() view returns(uint256)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) ConfidentialProtocolId() (*big.Int, error) {
	return _ConfidentialRBFPool.Contract.ConfidentialProtocolId(&_ConfidentialRBFPool.CallOpts)
}

// ConfidentialProtocolId is a free data retrieval call binding the contract method 0x8927b030.
//
// Solidity: function confidentialProtocolId() view returns(uint256)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) ConfidentialProtocolId() (*big.Int, error) {
	return _ConfidentialRBFPool.Contract.ConfidentialProtocolId(&_ConfidentialRBFPool.CallOpts)
}

// FundingGoal is a free data retrieval call binding the contract method 0x7a3a0e84.
//
// Solidity: function fundingGoal() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) FundingGoal(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "fundingGoal")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// FundingGoal is a free data retrieval call binding the contract method 0x7a3a0e84.
//
// Solidity: function fundingGoal() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) FundingGoal() (uint64, error) {
	return _ConfidentialRBFPool.Contract.FundingGoal(&_ConfidentialRBFPool.CallOpts)
}

// FundingGoal is a free data retrieval call binding the contract method 0x7a3a0e84.
//
// Solidity: function fundingGoal() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) FundingGoal() (uint64, error) {
	return _ConfidentialRBFPool.Contract.FundingGoal(&_ConfidentialRBFPool.CallOpts)
}

// GetMyPosition is a free data retrieval call binding the contract method 0x6a46834a.
//
// Solidity: function getMyPosition(address investor) view returns(bytes32 principal, bytes32 capAmount, bytes32 claimableYield, bytes32 claimedYield)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) GetMyPosition(opts *bind.CallOpts, investor common.Address) (struct {
	Principal      [32]byte
	CapAmount      [32]byte
	ClaimableYield [32]byte
	ClaimedYield   [32]byte
}, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "getMyPosition", investor)

	outstruct := new(struct {
		Principal      [32]byte
		CapAmount      [32]byte
		ClaimableYield [32]byte
		ClaimedYield   [32]byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Principal = *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	outstruct.CapAmount = *abi.ConvertType(out[1], new([32]byte)).(*[32]byte)
	outstruct.ClaimableYield = *abi.ConvertType(out[2], new([32]byte)).(*[32]byte)
	outstruct.ClaimedYield = *abi.ConvertType(out[3], new([32]byte)).(*[32]byte)

	return *outstruct, err

}

// GetMyPosition is a free data retrieval call binding the contract method 0x6a46834a.
//
// Solidity: function getMyPosition(address investor) view returns(bytes32 principal, bytes32 capAmount, bytes32 claimableYield, bytes32 claimedYield)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) GetMyPosition(investor common.Address) (struct {
	Principal      [32]byte
	CapAmount      [32]byte
	ClaimableYield [32]byte
	ClaimedYield   [32]byte
}, error) {
	return _ConfidentialRBFPool.Contract.GetMyPosition(&_ConfidentialRBFPool.CallOpts, investor)
}

// GetMyPosition is a free data retrieval call binding the contract method 0x6a46834a.
//
// Solidity: function getMyPosition(address investor) view returns(bytes32 principal, bytes32 capAmount, bytes32 claimableYield, bytes32 claimedYield)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) GetMyPosition(investor common.Address) (struct {
	Principal      [32]byte
	CapAmount      [32]byte
	ClaimableYield [32]byte
	ClaimedYield   [32]byte
}, error) {
	return _ConfidentialRBFPool.Contract.GetMyPosition(&_ConfidentialRBFPool.CallOpts, investor)
}

// GetPoolTotals is a free data retrieval call binding the contract method 0x1cb5e888.
//
// Solidity: function getPoolTotals() view returns(bytes32 totalPrincipal, bytes32 totalRepaid)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) GetPoolTotals(opts *bind.CallOpts) (struct {
	TotalPrincipal [32]byte
	TotalRepaid    [32]byte
}, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "getPoolTotals")

	outstruct := new(struct {
		TotalPrincipal [32]byte
		TotalRepaid    [32]byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TotalPrincipal = *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	outstruct.TotalRepaid = *abi.ConvertType(out[1], new([32]byte)).(*[32]byte)

	return *outstruct, err

}

// GetPoolTotals is a free data retrieval call binding the contract method 0x1cb5e888.
//
// Solidity: function getPoolTotals() view returns(bytes32 totalPrincipal, bytes32 totalRepaid)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) GetPoolTotals() (struct {
	TotalPrincipal [32]byte
	TotalRepaid    [32]byte
}, error) {
	return _ConfidentialRBFPool.Contract.GetPoolTotals(&_ConfidentialRBFPool.CallOpts)
}

// GetPoolTotals is a free data retrieval call binding the contract method 0x1cb5e888.
//
// Solidity: function getPoolTotals() view returns(bytes32 totalPrincipal, bytes32 totalRepaid)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) GetPoolTotals() (struct {
	TotalPrincipal [32]byte
	TotalRepaid    [32]byte
}, error) {
	return _ConfidentialRBFPool.Contract.GetPoolTotals(&_ConfidentialRBFPool.CallOpts)
}

// Oracle is a free data retrieval call binding the contract method 0x7dc0d1d0.
//
// Solidity: function oracle() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) Oracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "oracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Oracle is a free data retrieval call binding the contract method 0x7dc0d1d0.
//
// Solidity: function oracle() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) Oracle() (common.Address, error) {
	return _ConfidentialRBFPool.Contract.Oracle(&_ConfidentialRBFPool.CallOpts)
}

// Oracle is a free data retrieval call binding the contract method 0x7dc0d1d0.
//
// Solidity: function oracle() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) Oracle() (common.Address, error) {
	return _ConfidentialRBFPool.Contract.Oracle(&_ConfidentialRBFPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) Owner() (common.Address, error) {
	return _ConfidentialRBFPool.Contract.Owner(&_ConfidentialRBFPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) Owner() (common.Address, error) {
	return _ConfidentialRBFPool.Contract.Owner(&_ConfidentialRBFPool.CallOpts)
}

// PlatformFeeRecipient is a free data retrieval call binding the contract method 0xeb13554f.
//
// Solidity: function platformFeeRecipient() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) PlatformFeeRecipient(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "platformFeeRecipient")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PlatformFeeRecipient is a free data retrieval call binding the contract method 0xeb13554f.
//
// Solidity: function platformFeeRecipient() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) PlatformFeeRecipient() (common.Address, error) {
	return _ConfidentialRBFPool.Contract.PlatformFeeRecipient(&_ConfidentialRBFPool.CallOpts)
}

// PlatformFeeRecipient is a free data retrieval call binding the contract method 0xeb13554f.
//
// Solidity: function platformFeeRecipient() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) PlatformFeeRecipient() (common.Address, error) {
	return _ConfidentialRBFPool.Contract.PlatformFeeRecipient(&_ConfidentialRBFPool.CallOpts)
}

// PlatformOriginationFeeBps is a free data retrieval call binding the contract method 0x99cd3064.
//
// Solidity: function platformOriginationFeeBps() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) PlatformOriginationFeeBps(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "platformOriginationFeeBps")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// PlatformOriginationFeeBps is a free data retrieval call binding the contract method 0x99cd3064.
//
// Solidity: function platformOriginationFeeBps() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) PlatformOriginationFeeBps() (uint64, error) {
	return _ConfidentialRBFPool.Contract.PlatformOriginationFeeBps(&_ConfidentialRBFPool.CallOpts)
}

// PlatformOriginationFeeBps is a free data retrieval call binding the contract method 0x99cd3064.
//
// Solidity: function platformOriginationFeeBps() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) PlatformOriginationFeeBps() (uint64, error) {
	return _ConfidentialRBFPool.Contract.PlatformOriginationFeeBps(&_ConfidentialRBFPool.CallOpts)
}

// PlatformServicingFeeBps is a free data retrieval call binding the contract method 0xd7e68604.
//
// Solidity: function platformServicingFeeBps() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) PlatformServicingFeeBps(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "platformServicingFeeBps")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// PlatformServicingFeeBps is a free data retrieval call binding the contract method 0xd7e68604.
//
// Solidity: function platformServicingFeeBps() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) PlatformServicingFeeBps() (uint64, error) {
	return _ConfidentialRBFPool.Contract.PlatformServicingFeeBps(&_ConfidentialRBFPool.CallOpts)
}

// PlatformServicingFeeBps is a free data retrieval call binding the contract method 0xd7e68604.
//
// Solidity: function platformServicingFeeBps() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) PlatformServicingFeeBps() (uint64, error) {
	return _ConfidentialRBFPool.Contract.PlatformServicingFeeBps(&_ConfidentialRBFPool.CallOpts)
}

// RevenueShareBps is a free data retrieval call binding the contract method 0xa43cf41f.
//
// Solidity: function revenueShareBps() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) RevenueShareBps(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "revenueShareBps")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// RevenueShareBps is a free data retrieval call binding the contract method 0xa43cf41f.
//
// Solidity: function revenueShareBps() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) RevenueShareBps() (uint64, error) {
	return _ConfidentialRBFPool.Contract.RevenueShareBps(&_ConfidentialRBFPool.CallOpts)
}

// RevenueShareBps is a free data retrieval call binding the contract method 0xa43cf41f.
//
// Solidity: function revenueShareBps() view returns(uint64)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) RevenueShareBps() (uint64, error) {
	return _ConfidentialRBFPool.Contract.RevenueShareBps(&_ConfidentialRBFPool.CallOpts)
}

// Startup is a free data retrieval call binding the contract method 0xb3892c64.
//
// Solidity: function startup() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) Startup(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "startup")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Startup is a free data retrieval call binding the contract method 0xb3892c64.
//
// Solidity: function startup() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) Startup() (common.Address, error) {
	return _ConfidentialRBFPool.Contract.Startup(&_ConfidentialRBFPool.CallOpts)
}

// Startup is a free data retrieval call binding the contract method 0xb3892c64.
//
// Solidity: function startup() view returns(address)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) Startup() (common.Address, error) {
	return _ConfidentialRBFPool.Contract.Startup(&_ConfidentialRBFPool.CallOpts)
}

// State is a free data retrieval call binding the contract method 0xc19d93fb.
//
// Solidity: function state() view returns(uint8)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCaller) State(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _ConfidentialRBFPool.contract.Call(opts, &out, "state")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// State is a free data retrieval call binding the contract method 0xc19d93fb.
//
// Solidity: function state() view returns(uint8)
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) State() (uint8, error) {
	return _ConfidentialRBFPool.Contract.State(&_ConfidentialRBFPool.CallOpts)
}

// State is a free data retrieval call binding the contract method 0xc19d93fb.
//
// Solidity: function state() view returns(uint8)
func (_ConfidentialRBFPool *ConfidentialRBFPoolCallerSession) State() (uint8, error) {
	return _ConfidentialRBFPool.Contract.State(&_ConfidentialRBFPool.CallOpts)
}

// ActivatePool is a paid mutator transaction binding the contract method 0xa8e67bfc.
//
// Solidity: function activatePool() returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactor) ActivatePool(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ConfidentialRBFPool.contract.Transact(opts, "activatePool")
}

// ActivatePool is a paid mutator transaction binding the contract method 0xa8e67bfc.
//
// Solidity: function activatePool() returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) ActivatePool() (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.ActivatePool(&_ConfidentialRBFPool.TransactOpts)
}

// ActivatePool is a paid mutator transaction binding the contract method 0xa8e67bfc.
//
// Solidity: function activatePool() returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactorSession) ActivatePool() (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.ActivatePool(&_ConfidentialRBFPool.TransactOpts)
}

// ClaimYield is a paid mutator transaction binding the contract method 0x406cf229.
//
// Solidity: function claimYield() returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactor) ClaimYield(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ConfidentialRBFPool.contract.Transact(opts, "claimYield")
}

// ClaimYield is a paid mutator transaction binding the contract method 0x406cf229.
//
// Solidity: function claimYield() returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) ClaimYield() (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.ClaimYield(&_ConfidentialRBFPool.TransactOpts)
}

// ClaimYield is a paid mutator transaction binding the contract method 0x406cf229.
//
// Solidity: function claimYield() returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactorSession) ClaimYield() (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.ClaimYield(&_ConfidentialRBFPool.TransactOpts)
}

// CompletePool is a paid mutator transaction binding the contract method 0xe6d6f7fd.
//
// Solidity: function completePool() returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactor) CompletePool(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ConfidentialRBFPool.contract.Transact(opts, "completePool")
}

// CompletePool is a paid mutator transaction binding the contract method 0xe6d6f7fd.
//
// Solidity: function completePool() returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) CompletePool() (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.CompletePool(&_ConfidentialRBFPool.TransactOpts)
}

// CompletePool is a paid mutator transaction binding the contract method 0xe6d6f7fd.
//
// Solidity: function completePool() returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactorSession) CompletePool() (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.CompletePool(&_ConfidentialRBFPool.TransactOpts)
}

// DepositRevenue is a paid mutator transaction binding the contract method 0xafa958bf.
//
// Solidity: function depositRevenue(bytes32 encryptedRevenue, bytes inputProof) returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactor) DepositRevenue(opts *bind.TransactOpts, encryptedRevenue [32]byte, inputProof []byte) (*types.Transaction, error) {
	return _ConfidentialRBFPool.contract.Transact(opts, "depositRevenue", encryptedRevenue, inputProof)
}

// DepositRevenue is a paid mutator transaction binding the contract method 0xafa958bf.
//
// Solidity: function depositRevenue(bytes32 encryptedRevenue, bytes inputProof) returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) DepositRevenue(encryptedRevenue [32]byte, inputProof []byte) (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.DepositRevenue(&_ConfidentialRBFPool.TransactOpts, encryptedRevenue, inputProof)
}

// DepositRevenue is a paid mutator transaction binding the contract method 0xafa958bf.
//
// Solidity: function depositRevenue(bytes32 encryptedRevenue, bytes inputProof) returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactorSession) DepositRevenue(encryptedRevenue [32]byte, inputProof []byte) (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.DepositRevenue(&_ConfidentialRBFPool.TransactOpts, encryptedRevenue, inputProof)
}

// Invest is a paid mutator transaction binding the contract method 0xa162174e.
//
// Solidity: function invest(bytes32 encryptedAmount, bytes inputProof) returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactor) Invest(opts *bind.TransactOpts, encryptedAmount [32]byte, inputProof []byte) (*types.Transaction, error) {
	return _ConfidentialRBFPool.contract.Transact(opts, "invest", encryptedAmount, inputProof)
}

// Invest is a paid mutator transaction binding the contract method 0xa162174e.
//
// Solidity: function invest(bytes32 encryptedAmount, bytes inputProof) returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) Invest(encryptedAmount [32]byte, inputProof []byte) (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.Invest(&_ConfidentialRBFPool.TransactOpts, encryptedAmount, inputProof)
}

// Invest is a paid mutator transaction binding the contract method 0xa162174e.
//
// Solidity: function invest(bytes32 encryptedAmount, bytes inputProof) returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactorSession) Invest(encryptedAmount [32]byte, inputProof []byte) (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.Invest(&_ConfidentialRBFPool.TransactOpts, encryptedAmount, inputProof)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ConfidentialRBFPool.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) RenounceOwnership() (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.RenounceOwnership(&_ConfidentialRBFPool.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.RenounceOwnership(&_ConfidentialRBFPool.TransactOpts)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _ConfidentialRBFPool.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.TransferOwnership(&_ConfidentialRBFPool.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ConfidentialRBFPool *ConfidentialRBFPoolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _ConfidentialRBFPool.Contract.TransferOwnership(&_ConfidentialRBFPool.TransactOpts, newOwner)
}

// ConfidentialRBFPoolInvestedIterator is returned from FilterInvested and is used to iterate over the raw logs and unpacked data for Invested events raised by the ConfidentialRBFPool contract.
type ConfidentialRBFPoolInvestedIterator struct {
	Event *ConfidentialRBFPoolInvested // Event containing the contract specifics and raw log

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
func (it *ConfidentialRBFPoolInvestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConfidentialRBFPoolInvested)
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
		it.Event = new(ConfidentialRBFPoolInvested)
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
func (it *ConfidentialRBFPoolInvestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConfidentialRBFPoolInvestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConfidentialRBFPoolInvested represents a Invested event raised by the ConfidentialRBFPool contract.
type ConfidentialRBFPoolInvested struct {
	Investor common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterInvested is a free log retrieval operation binding the contract event 0xcbb217ba4b5dcd6d9c1ecf52e874be5dc26237e9f198d0f086097c419333366b.
//
// Solidity: event Invested(address indexed investor)
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) FilterInvested(opts *bind.FilterOpts, investor []common.Address) (*ConfidentialRBFPoolInvestedIterator, error) {

	var investorRule []interface{}
	for _, investorItem := range investor {
		investorRule = append(investorRule, investorItem)
	}

	logs, sub, err := _ConfidentialRBFPool.contract.FilterLogs(opts, "Invested", investorRule)
	if err != nil {
		return nil, err
	}
	return &ConfidentialRBFPoolInvestedIterator{contract: _ConfidentialRBFPool.contract, event: "Invested", logs: logs, sub: sub}, nil
}

// WatchInvested is a free log subscription operation binding the contract event 0xcbb217ba4b5dcd6d9c1ecf52e874be5dc26237e9f198d0f086097c419333366b.
//
// Solidity: event Invested(address indexed investor)
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) WatchInvested(opts *bind.WatchOpts, sink chan<- *ConfidentialRBFPoolInvested, investor []common.Address) (event.Subscription, error) {

	var investorRule []interface{}
	for _, investorItem := range investor {
		investorRule = append(investorRule, investorItem)
	}

	logs, sub, err := _ConfidentialRBFPool.contract.WatchLogs(opts, "Invested", investorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConfidentialRBFPoolInvested)
				if err := _ConfidentialRBFPool.contract.UnpackLog(event, "Invested", log); err != nil {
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

// ParseInvested is a log parse operation binding the contract event 0xcbb217ba4b5dcd6d9c1ecf52e874be5dc26237e9f198d0f086097c419333366b.
//
// Solidity: event Invested(address indexed investor)
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) ParseInvested(log types.Log) (*ConfidentialRBFPoolInvested, error) {
	event := new(ConfidentialRBFPoolInvested)
	if err := _ConfidentialRBFPool.contract.UnpackLog(event, "Invested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConfidentialRBFPoolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the ConfidentialRBFPool contract.
type ConfidentialRBFPoolOwnershipTransferredIterator struct {
	Event *ConfidentialRBFPoolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *ConfidentialRBFPoolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConfidentialRBFPoolOwnershipTransferred)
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
		it.Event = new(ConfidentialRBFPoolOwnershipTransferred)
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
func (it *ConfidentialRBFPoolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConfidentialRBFPoolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConfidentialRBFPoolOwnershipTransferred represents a OwnershipTransferred event raised by the ConfidentialRBFPool contract.
type ConfidentialRBFPoolOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*ConfidentialRBFPoolOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ConfidentialRBFPool.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &ConfidentialRBFPoolOwnershipTransferredIterator{contract: _ConfidentialRBFPool.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *ConfidentialRBFPoolOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ConfidentialRBFPool.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConfidentialRBFPoolOwnershipTransferred)
				if err := _ConfidentialRBFPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) ParseOwnershipTransferred(log types.Log) (*ConfidentialRBFPoolOwnershipTransferred, error) {
	event := new(ConfidentialRBFPoolOwnershipTransferred)
	if err := _ConfidentialRBFPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConfidentialRBFPoolPoolActivatedIterator is returned from FilterPoolActivated and is used to iterate over the raw logs and unpacked data for PoolActivated events raised by the ConfidentialRBFPool contract.
type ConfidentialRBFPoolPoolActivatedIterator struct {
	Event *ConfidentialRBFPoolPoolActivated // Event containing the contract specifics and raw log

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
func (it *ConfidentialRBFPoolPoolActivatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConfidentialRBFPoolPoolActivated)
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
		it.Event = new(ConfidentialRBFPoolPoolActivated)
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
func (it *ConfidentialRBFPoolPoolActivatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConfidentialRBFPoolPoolActivatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConfidentialRBFPoolPoolActivated represents a PoolActivated event raised by the ConfidentialRBFPool contract.
type ConfidentialRBFPoolPoolActivated struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPoolActivated is a free log retrieval operation binding the contract event 0x3d31b97eef590df350bb2cdbc390034c613c9f23ea6ae1906682628c85248b53.
//
// Solidity: event PoolActivated()
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) FilterPoolActivated(opts *bind.FilterOpts) (*ConfidentialRBFPoolPoolActivatedIterator, error) {

	logs, sub, err := _ConfidentialRBFPool.contract.FilterLogs(opts, "PoolActivated")
	if err != nil {
		return nil, err
	}
	return &ConfidentialRBFPoolPoolActivatedIterator{contract: _ConfidentialRBFPool.contract, event: "PoolActivated", logs: logs, sub: sub}, nil
}

// WatchPoolActivated is a free log subscription operation binding the contract event 0x3d31b97eef590df350bb2cdbc390034c613c9f23ea6ae1906682628c85248b53.
//
// Solidity: event PoolActivated()
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) WatchPoolActivated(opts *bind.WatchOpts, sink chan<- *ConfidentialRBFPoolPoolActivated) (event.Subscription, error) {

	logs, sub, err := _ConfidentialRBFPool.contract.WatchLogs(opts, "PoolActivated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConfidentialRBFPoolPoolActivated)
				if err := _ConfidentialRBFPool.contract.UnpackLog(event, "PoolActivated", log); err != nil {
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

// ParsePoolActivated is a log parse operation binding the contract event 0x3d31b97eef590df350bb2cdbc390034c613c9f23ea6ae1906682628c85248b53.
//
// Solidity: event PoolActivated()
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) ParsePoolActivated(log types.Log) (*ConfidentialRBFPoolPoolActivated, error) {
	event := new(ConfidentialRBFPoolPoolActivated)
	if err := _ConfidentialRBFPool.contract.UnpackLog(event, "PoolActivated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConfidentialRBFPoolPoolCompletedIterator is returned from FilterPoolCompleted and is used to iterate over the raw logs and unpacked data for PoolCompleted events raised by the ConfidentialRBFPool contract.
type ConfidentialRBFPoolPoolCompletedIterator struct {
	Event *ConfidentialRBFPoolPoolCompleted // Event containing the contract specifics and raw log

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
func (it *ConfidentialRBFPoolPoolCompletedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConfidentialRBFPoolPoolCompleted)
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
		it.Event = new(ConfidentialRBFPoolPoolCompleted)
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
func (it *ConfidentialRBFPoolPoolCompletedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConfidentialRBFPoolPoolCompletedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConfidentialRBFPoolPoolCompleted represents a PoolCompleted event raised by the ConfidentialRBFPool contract.
type ConfidentialRBFPoolPoolCompleted struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPoolCompleted is a free log retrieval operation binding the contract event 0xcd69fa9896c4546b6ceac642f9fc45bf9603651c212d512911d735dc97f99f72.
//
// Solidity: event PoolCompleted()
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) FilterPoolCompleted(opts *bind.FilterOpts) (*ConfidentialRBFPoolPoolCompletedIterator, error) {

	logs, sub, err := _ConfidentialRBFPool.contract.FilterLogs(opts, "PoolCompleted")
	if err != nil {
		return nil, err
	}
	return &ConfidentialRBFPoolPoolCompletedIterator{contract: _ConfidentialRBFPool.contract, event: "PoolCompleted", logs: logs, sub: sub}, nil
}

// WatchPoolCompleted is a free log subscription operation binding the contract event 0xcd69fa9896c4546b6ceac642f9fc45bf9603651c212d512911d735dc97f99f72.
//
// Solidity: event PoolCompleted()
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) WatchPoolCompleted(opts *bind.WatchOpts, sink chan<- *ConfidentialRBFPoolPoolCompleted) (event.Subscription, error) {

	logs, sub, err := _ConfidentialRBFPool.contract.WatchLogs(opts, "PoolCompleted")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConfidentialRBFPoolPoolCompleted)
				if err := _ConfidentialRBFPool.contract.UnpackLog(event, "PoolCompleted", log); err != nil {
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
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) ParsePoolCompleted(log types.Log) (*ConfidentialRBFPoolPoolCompleted, error) {
	event := new(ConfidentialRBFPoolPoolCompleted)
	if err := _ConfidentialRBFPool.contract.UnpackLog(event, "PoolCompleted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConfidentialRBFPoolRevenueDepositedIterator is returned from FilterRevenueDeposited and is used to iterate over the raw logs and unpacked data for RevenueDeposited events raised by the ConfidentialRBFPool contract.
type ConfidentialRBFPoolRevenueDepositedIterator struct {
	Event *ConfidentialRBFPoolRevenueDeposited // Event containing the contract specifics and raw log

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
func (it *ConfidentialRBFPoolRevenueDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConfidentialRBFPoolRevenueDeposited)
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
		it.Event = new(ConfidentialRBFPoolRevenueDeposited)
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
func (it *ConfidentialRBFPoolRevenueDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConfidentialRBFPoolRevenueDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConfidentialRBFPoolRevenueDeposited represents a RevenueDeposited event raised by the ConfidentialRBFPool contract.
type ConfidentialRBFPoolRevenueDeposited struct {
	Depositor common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRevenueDeposited is a free log retrieval operation binding the contract event 0x31422c2bb4520da082dbfb5581b353118dc4137ea8f53a074b0278690b0276d4.
//
// Solidity: event RevenueDeposited(address indexed depositor)
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) FilterRevenueDeposited(opts *bind.FilterOpts, depositor []common.Address) (*ConfidentialRBFPoolRevenueDepositedIterator, error) {

	var depositorRule []interface{}
	for _, depositorItem := range depositor {
		depositorRule = append(depositorRule, depositorItem)
	}

	logs, sub, err := _ConfidentialRBFPool.contract.FilterLogs(opts, "RevenueDeposited", depositorRule)
	if err != nil {
		return nil, err
	}
	return &ConfidentialRBFPoolRevenueDepositedIterator{contract: _ConfidentialRBFPool.contract, event: "RevenueDeposited", logs: logs, sub: sub}, nil
}

// WatchRevenueDeposited is a free log subscription operation binding the contract event 0x31422c2bb4520da082dbfb5581b353118dc4137ea8f53a074b0278690b0276d4.
//
// Solidity: event RevenueDeposited(address indexed depositor)
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) WatchRevenueDeposited(opts *bind.WatchOpts, sink chan<- *ConfidentialRBFPoolRevenueDeposited, depositor []common.Address) (event.Subscription, error) {

	var depositorRule []interface{}
	for _, depositorItem := range depositor {
		depositorRule = append(depositorRule, depositorItem)
	}

	logs, sub, err := _ConfidentialRBFPool.contract.WatchLogs(opts, "RevenueDeposited", depositorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConfidentialRBFPoolRevenueDeposited)
				if err := _ConfidentialRBFPool.contract.UnpackLog(event, "RevenueDeposited", log); err != nil {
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

// ParseRevenueDeposited is a log parse operation binding the contract event 0x31422c2bb4520da082dbfb5581b353118dc4137ea8f53a074b0278690b0276d4.
//
// Solidity: event RevenueDeposited(address indexed depositor)
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) ParseRevenueDeposited(log types.Log) (*ConfidentialRBFPoolRevenueDeposited, error) {
	event := new(ConfidentialRBFPoolRevenueDeposited)
	if err := _ConfidentialRBFPool.contract.UnpackLog(event, "RevenueDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConfidentialRBFPoolYieldClaimedIterator is returned from FilterYieldClaimed and is used to iterate over the raw logs and unpacked data for YieldClaimed events raised by the ConfidentialRBFPool contract.
type ConfidentialRBFPoolYieldClaimedIterator struct {
	Event *ConfidentialRBFPoolYieldClaimed // Event containing the contract specifics and raw log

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
func (it *ConfidentialRBFPoolYieldClaimedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConfidentialRBFPoolYieldClaimed)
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
		it.Event = new(ConfidentialRBFPoolYieldClaimed)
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
func (it *ConfidentialRBFPoolYieldClaimedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConfidentialRBFPoolYieldClaimedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConfidentialRBFPoolYieldClaimed represents a YieldClaimed event raised by the ConfidentialRBFPool contract.
type ConfidentialRBFPoolYieldClaimed struct {
	Investor common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterYieldClaimed is a free log retrieval operation binding the contract event 0x45880b8ff1fec89dc472da28416904ffe00f56b4f2b0fd856b7c74698de07596.
//
// Solidity: event YieldClaimed(address indexed investor)
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) FilterYieldClaimed(opts *bind.FilterOpts, investor []common.Address) (*ConfidentialRBFPoolYieldClaimedIterator, error) {

	var investorRule []interface{}
	for _, investorItem := range investor {
		investorRule = append(investorRule, investorItem)
	}

	logs, sub, err := _ConfidentialRBFPool.contract.FilterLogs(opts, "YieldClaimed", investorRule)
	if err != nil {
		return nil, err
	}
	return &ConfidentialRBFPoolYieldClaimedIterator{contract: _ConfidentialRBFPool.contract, event: "YieldClaimed", logs: logs, sub: sub}, nil
}

// WatchYieldClaimed is a free log subscription operation binding the contract event 0x45880b8ff1fec89dc472da28416904ffe00f56b4f2b0fd856b7c74698de07596.
//
// Solidity: event YieldClaimed(address indexed investor)
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) WatchYieldClaimed(opts *bind.WatchOpts, sink chan<- *ConfidentialRBFPoolYieldClaimed, investor []common.Address) (event.Subscription, error) {

	var investorRule []interface{}
	for _, investorItem := range investor {
		investorRule = append(investorRule, investorItem)
	}

	logs, sub, err := _ConfidentialRBFPool.contract.WatchLogs(opts, "YieldClaimed", investorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConfidentialRBFPoolYieldClaimed)
				if err := _ConfidentialRBFPool.contract.UnpackLog(event, "YieldClaimed", log); err != nil {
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

// ParseYieldClaimed is a log parse operation binding the contract event 0x45880b8ff1fec89dc472da28416904ffe00f56b4f2b0fd856b7c74698de07596.
//
// Solidity: event YieldClaimed(address indexed investor)
func (_ConfidentialRBFPool *ConfidentialRBFPoolFilterer) ParseYieldClaimed(log types.Log) (*ConfidentialRBFPoolYieldClaimed, error) {
	event := new(ConfidentialRBFPoolYieldClaimed)
	if err := _ConfidentialRBFPool.contract.UnpackLog(event, "YieldClaimed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
