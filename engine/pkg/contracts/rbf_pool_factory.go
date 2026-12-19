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

// RBFPoolFactoryMetaData contains all meta data concerning the RBFPoolFactory contract.
var RBFPoolFactoryMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"_paymentToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_platformFeeRecipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_defaultPool\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"allPools\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"createPool\",\"inputs\":[{\"name\":\"_tokenName\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_tokenSymbol\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_startup\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_fundingGoal\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_duration\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_capMultiplierBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_platformOriginationFeeBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_defaultFundFeeBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_platformServicingFeeBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"poolAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"defaultPool\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"paymentToken\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"platformFeeRecipient\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setDefaultPool\",\"inputs\":[{\"name\":\"_newDefaultPool\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setPlatformFeeRecipient\",\"inputs\":[{\"name\":\"_newRecipient\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"startupPools\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalPools\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PoolCreated\",\"inputs\":[{\"name\":\"poolAddress\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"startup\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"fundingGoal\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"capMultiplierBps\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"duration\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]}]",
}

// RBFPoolFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use RBFPoolFactoryMetaData.ABI instead.
var RBFPoolFactoryABI = RBFPoolFactoryMetaData.ABI

// RBFPoolFactory is an auto generated Go binding around an Ethereum contract.
type RBFPoolFactory struct {
	RBFPoolFactoryCaller     // Read-only binding to the contract
	RBFPoolFactoryTransactor // Write-only binding to the contract
	RBFPoolFactoryFilterer   // Log filterer for contract events
}

// RBFPoolFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type RBFPoolFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RBFPoolFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RBFPoolFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RBFPoolFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RBFPoolFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RBFPoolFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RBFPoolFactorySession struct {
	Contract     *RBFPoolFactory   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// RBFPoolFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RBFPoolFactoryCallerSession struct {
	Contract *RBFPoolFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// RBFPoolFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RBFPoolFactoryTransactorSession struct {
	Contract     *RBFPoolFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// RBFPoolFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type RBFPoolFactoryRaw struct {
	Contract *RBFPoolFactory // Generic contract binding to access the raw methods on
}

// RBFPoolFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RBFPoolFactoryCallerRaw struct {
	Contract *RBFPoolFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// RBFPoolFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RBFPoolFactoryTransactorRaw struct {
	Contract *RBFPoolFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRBFPoolFactory creates a new instance of RBFPoolFactory, bound to a specific deployed contract.
func NewRBFPoolFactory(address common.Address, backend bind.ContractBackend) (*RBFPoolFactory, error) {
	contract, err := bindRBFPoolFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &RBFPoolFactory{RBFPoolFactoryCaller: RBFPoolFactoryCaller{contract: contract}, RBFPoolFactoryTransactor: RBFPoolFactoryTransactor{contract: contract}, RBFPoolFactoryFilterer: RBFPoolFactoryFilterer{contract: contract}}, nil
}

// NewRBFPoolFactoryCaller creates a new read-only instance of RBFPoolFactory, bound to a specific deployed contract.
func NewRBFPoolFactoryCaller(address common.Address, caller bind.ContractCaller) (*RBFPoolFactoryCaller, error) {
	contract, err := bindRBFPoolFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RBFPoolFactoryCaller{contract: contract}, nil
}

// NewRBFPoolFactoryTransactor creates a new write-only instance of RBFPoolFactory, bound to a specific deployed contract.
func NewRBFPoolFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*RBFPoolFactoryTransactor, error) {
	contract, err := bindRBFPoolFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RBFPoolFactoryTransactor{contract: contract}, nil
}

// NewRBFPoolFactoryFilterer creates a new log filterer instance of RBFPoolFactory, bound to a specific deployed contract.
func NewRBFPoolFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*RBFPoolFactoryFilterer, error) {
	contract, err := bindRBFPoolFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RBFPoolFactoryFilterer{contract: contract}, nil
}

// bindRBFPoolFactory binds a generic wrapper to an already deployed contract.
func bindRBFPoolFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RBFPoolFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RBFPoolFactory *RBFPoolFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RBFPoolFactory.Contract.RBFPoolFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RBFPoolFactory *RBFPoolFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.RBFPoolFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RBFPoolFactory *RBFPoolFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.RBFPoolFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RBFPoolFactory *RBFPoolFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RBFPoolFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RBFPoolFactory *RBFPoolFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RBFPoolFactory *RBFPoolFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.contract.Transact(opts, method, params...)
}

// AllPools is a free data retrieval call binding the contract method 0x41d1de97.
//
// Solidity: function allPools(uint256 ) view returns(address)
func (_RBFPoolFactory *RBFPoolFactoryCaller) AllPools(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _RBFPoolFactory.contract.Call(opts, &out, "allPools", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AllPools is a free data retrieval call binding the contract method 0x41d1de97.
//
// Solidity: function allPools(uint256 ) view returns(address)
func (_RBFPoolFactory *RBFPoolFactorySession) AllPools(arg0 *big.Int) (common.Address, error) {
	return _RBFPoolFactory.Contract.AllPools(&_RBFPoolFactory.CallOpts, arg0)
}

// AllPools is a free data retrieval call binding the contract method 0x41d1de97.
//
// Solidity: function allPools(uint256 ) view returns(address)
func (_RBFPoolFactory *RBFPoolFactoryCallerSession) AllPools(arg0 *big.Int) (common.Address, error) {
	return _RBFPoolFactory.Contract.AllPools(&_RBFPoolFactory.CallOpts, arg0)
}

// DefaultPool is a free data retrieval call binding the contract method 0x3cc74225.
//
// Solidity: function defaultPool() view returns(address)
func (_RBFPoolFactory *RBFPoolFactoryCaller) DefaultPool(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RBFPoolFactory.contract.Call(opts, &out, "defaultPool")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DefaultPool is a free data retrieval call binding the contract method 0x3cc74225.
//
// Solidity: function defaultPool() view returns(address)
func (_RBFPoolFactory *RBFPoolFactorySession) DefaultPool() (common.Address, error) {
	return _RBFPoolFactory.Contract.DefaultPool(&_RBFPoolFactory.CallOpts)
}

// DefaultPool is a free data retrieval call binding the contract method 0x3cc74225.
//
// Solidity: function defaultPool() view returns(address)
func (_RBFPoolFactory *RBFPoolFactoryCallerSession) DefaultPool() (common.Address, error) {
	return _RBFPoolFactory.Contract.DefaultPool(&_RBFPoolFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RBFPoolFactory *RBFPoolFactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RBFPoolFactory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RBFPoolFactory *RBFPoolFactorySession) Owner() (common.Address, error) {
	return _RBFPoolFactory.Contract.Owner(&_RBFPoolFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RBFPoolFactory *RBFPoolFactoryCallerSession) Owner() (common.Address, error) {
	return _RBFPoolFactory.Contract.Owner(&_RBFPoolFactory.CallOpts)
}

// PaymentToken is a free data retrieval call binding the contract method 0x3013ce29.
//
// Solidity: function paymentToken() view returns(address)
func (_RBFPoolFactory *RBFPoolFactoryCaller) PaymentToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RBFPoolFactory.contract.Call(opts, &out, "paymentToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PaymentToken is a free data retrieval call binding the contract method 0x3013ce29.
//
// Solidity: function paymentToken() view returns(address)
func (_RBFPoolFactory *RBFPoolFactorySession) PaymentToken() (common.Address, error) {
	return _RBFPoolFactory.Contract.PaymentToken(&_RBFPoolFactory.CallOpts)
}

// PaymentToken is a free data retrieval call binding the contract method 0x3013ce29.
//
// Solidity: function paymentToken() view returns(address)
func (_RBFPoolFactory *RBFPoolFactoryCallerSession) PaymentToken() (common.Address, error) {
	return _RBFPoolFactory.Contract.PaymentToken(&_RBFPoolFactory.CallOpts)
}

// PlatformFeeRecipient is a free data retrieval call binding the contract method 0xeb13554f.
//
// Solidity: function platformFeeRecipient() view returns(address)
func (_RBFPoolFactory *RBFPoolFactoryCaller) PlatformFeeRecipient(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RBFPoolFactory.contract.Call(opts, &out, "platformFeeRecipient")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PlatformFeeRecipient is a free data retrieval call binding the contract method 0xeb13554f.
//
// Solidity: function platformFeeRecipient() view returns(address)
func (_RBFPoolFactory *RBFPoolFactorySession) PlatformFeeRecipient() (common.Address, error) {
	return _RBFPoolFactory.Contract.PlatformFeeRecipient(&_RBFPoolFactory.CallOpts)
}

// PlatformFeeRecipient is a free data retrieval call binding the contract method 0xeb13554f.
//
// Solidity: function platformFeeRecipient() view returns(address)
func (_RBFPoolFactory *RBFPoolFactoryCallerSession) PlatformFeeRecipient() (common.Address, error) {
	return _RBFPoolFactory.Contract.PlatformFeeRecipient(&_RBFPoolFactory.CallOpts)
}

// StartupPools is a free data retrieval call binding the contract method 0xe7732f22.
//
// Solidity: function startupPools(address , uint256 ) view returns(address)
func (_RBFPoolFactory *RBFPoolFactoryCaller) StartupPools(opts *bind.CallOpts, arg0 common.Address, arg1 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _RBFPoolFactory.contract.Call(opts, &out, "startupPools", arg0, arg1)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StartupPools is a free data retrieval call binding the contract method 0xe7732f22.
//
// Solidity: function startupPools(address , uint256 ) view returns(address)
func (_RBFPoolFactory *RBFPoolFactorySession) StartupPools(arg0 common.Address, arg1 *big.Int) (common.Address, error) {
	return _RBFPoolFactory.Contract.StartupPools(&_RBFPoolFactory.CallOpts, arg0, arg1)
}

// StartupPools is a free data retrieval call binding the contract method 0xe7732f22.
//
// Solidity: function startupPools(address , uint256 ) view returns(address)
func (_RBFPoolFactory *RBFPoolFactoryCallerSession) StartupPools(arg0 common.Address, arg1 *big.Int) (common.Address, error) {
	return _RBFPoolFactory.Contract.StartupPools(&_RBFPoolFactory.CallOpts, arg0, arg1)
}

// TotalPools is a free data retrieval call binding the contract method 0xab3c7e52.
//
// Solidity: function totalPools() view returns(uint256)
func (_RBFPoolFactory *RBFPoolFactoryCaller) TotalPools(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RBFPoolFactory.contract.Call(opts, &out, "totalPools")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalPools is a free data retrieval call binding the contract method 0xab3c7e52.
//
// Solidity: function totalPools() view returns(uint256)
func (_RBFPoolFactory *RBFPoolFactorySession) TotalPools() (*big.Int, error) {
	return _RBFPoolFactory.Contract.TotalPools(&_RBFPoolFactory.CallOpts)
}

// TotalPools is a free data retrieval call binding the contract method 0xab3c7e52.
//
// Solidity: function totalPools() view returns(uint256)
func (_RBFPoolFactory *RBFPoolFactoryCallerSession) TotalPools() (*big.Int, error) {
	return _RBFPoolFactory.Contract.TotalPools(&_RBFPoolFactory.CallOpts)
}

// CreatePool is a paid mutator transaction binding the contract method 0xb4857026.
//
// Solidity: function createPool(string _tokenName, string _tokenSymbol, address _startup, uint256 _fundingGoal, uint256 _duration, uint256 _capMultiplierBps, uint256 _platformOriginationFeeBps, uint256 _defaultFundFeeBps, uint256 _platformServicingFeeBps) returns(address poolAddress)
func (_RBFPoolFactory *RBFPoolFactoryTransactor) CreatePool(opts *bind.TransactOpts, _tokenName string, _tokenSymbol string, _startup common.Address, _fundingGoal *big.Int, _duration *big.Int, _capMultiplierBps *big.Int, _platformOriginationFeeBps *big.Int, _defaultFundFeeBps *big.Int, _platformServicingFeeBps *big.Int) (*types.Transaction, error) {
	return _RBFPoolFactory.contract.Transact(opts, "createPool", _tokenName, _tokenSymbol, _startup, _fundingGoal, _duration, _capMultiplierBps, _platformOriginationFeeBps, _defaultFundFeeBps, _platformServicingFeeBps)
}

// CreatePool is a paid mutator transaction binding the contract method 0xb4857026.
//
// Solidity: function createPool(string _tokenName, string _tokenSymbol, address _startup, uint256 _fundingGoal, uint256 _duration, uint256 _capMultiplierBps, uint256 _platformOriginationFeeBps, uint256 _defaultFundFeeBps, uint256 _platformServicingFeeBps) returns(address poolAddress)
func (_RBFPoolFactory *RBFPoolFactorySession) CreatePool(_tokenName string, _tokenSymbol string, _startup common.Address, _fundingGoal *big.Int, _duration *big.Int, _capMultiplierBps *big.Int, _platformOriginationFeeBps *big.Int, _defaultFundFeeBps *big.Int, _platformServicingFeeBps *big.Int) (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.CreatePool(&_RBFPoolFactory.TransactOpts, _tokenName, _tokenSymbol, _startup, _fundingGoal, _duration, _capMultiplierBps, _platformOriginationFeeBps, _defaultFundFeeBps, _platformServicingFeeBps)
}

// CreatePool is a paid mutator transaction binding the contract method 0xb4857026.
//
// Solidity: function createPool(string _tokenName, string _tokenSymbol, address _startup, uint256 _fundingGoal, uint256 _duration, uint256 _capMultiplierBps, uint256 _platformOriginationFeeBps, uint256 _defaultFundFeeBps, uint256 _platformServicingFeeBps) returns(address poolAddress)
func (_RBFPoolFactory *RBFPoolFactoryTransactorSession) CreatePool(_tokenName string, _tokenSymbol string, _startup common.Address, _fundingGoal *big.Int, _duration *big.Int, _capMultiplierBps *big.Int, _platformOriginationFeeBps *big.Int, _defaultFundFeeBps *big.Int, _platformServicingFeeBps *big.Int) (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.CreatePool(&_RBFPoolFactory.TransactOpts, _tokenName, _tokenSymbol, _startup, _fundingGoal, _duration, _capMultiplierBps, _platformOriginationFeeBps, _defaultFundFeeBps, _platformServicingFeeBps)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RBFPoolFactory *RBFPoolFactoryTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RBFPoolFactory.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RBFPoolFactory *RBFPoolFactorySession) RenounceOwnership() (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.RenounceOwnership(&_RBFPoolFactory.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RBFPoolFactory *RBFPoolFactoryTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.RenounceOwnership(&_RBFPoolFactory.TransactOpts)
}

// SetDefaultPool is a paid mutator transaction binding the contract method 0x8c192ed4.
//
// Solidity: function setDefaultPool(address _newDefaultPool) returns()
func (_RBFPoolFactory *RBFPoolFactoryTransactor) SetDefaultPool(opts *bind.TransactOpts, _newDefaultPool common.Address) (*types.Transaction, error) {
	return _RBFPoolFactory.contract.Transact(opts, "setDefaultPool", _newDefaultPool)
}

// SetDefaultPool is a paid mutator transaction binding the contract method 0x8c192ed4.
//
// Solidity: function setDefaultPool(address _newDefaultPool) returns()
func (_RBFPoolFactory *RBFPoolFactorySession) SetDefaultPool(_newDefaultPool common.Address) (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.SetDefaultPool(&_RBFPoolFactory.TransactOpts, _newDefaultPool)
}

// SetDefaultPool is a paid mutator transaction binding the contract method 0x8c192ed4.
//
// Solidity: function setDefaultPool(address _newDefaultPool) returns()
func (_RBFPoolFactory *RBFPoolFactoryTransactorSession) SetDefaultPool(_newDefaultPool common.Address) (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.SetDefaultPool(&_RBFPoolFactory.TransactOpts, _newDefaultPool)
}

// SetPlatformFeeRecipient is a paid mutator transaction binding the contract method 0x1871e243.
//
// Solidity: function setPlatformFeeRecipient(address _newRecipient) returns()
func (_RBFPoolFactory *RBFPoolFactoryTransactor) SetPlatformFeeRecipient(opts *bind.TransactOpts, _newRecipient common.Address) (*types.Transaction, error) {
	return _RBFPoolFactory.contract.Transact(opts, "setPlatformFeeRecipient", _newRecipient)
}

// SetPlatformFeeRecipient is a paid mutator transaction binding the contract method 0x1871e243.
//
// Solidity: function setPlatformFeeRecipient(address _newRecipient) returns()
func (_RBFPoolFactory *RBFPoolFactorySession) SetPlatformFeeRecipient(_newRecipient common.Address) (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.SetPlatformFeeRecipient(&_RBFPoolFactory.TransactOpts, _newRecipient)
}

// SetPlatformFeeRecipient is a paid mutator transaction binding the contract method 0x1871e243.
//
// Solidity: function setPlatformFeeRecipient(address _newRecipient) returns()
func (_RBFPoolFactory *RBFPoolFactoryTransactorSession) SetPlatformFeeRecipient(_newRecipient common.Address) (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.SetPlatformFeeRecipient(&_RBFPoolFactory.TransactOpts, _newRecipient)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RBFPoolFactory *RBFPoolFactoryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _RBFPoolFactory.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RBFPoolFactory *RBFPoolFactorySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.TransferOwnership(&_RBFPoolFactory.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RBFPoolFactory *RBFPoolFactoryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _RBFPoolFactory.Contract.TransferOwnership(&_RBFPoolFactory.TransactOpts, newOwner)
}

// RBFPoolFactoryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the RBFPoolFactory contract.
type RBFPoolFactoryOwnershipTransferredIterator struct {
	Event *RBFPoolFactoryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *RBFPoolFactoryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolFactoryOwnershipTransferred)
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
		it.Event = new(RBFPoolFactoryOwnershipTransferred)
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
func (it *RBFPoolFactoryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolFactoryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolFactoryOwnershipTransferred represents a OwnershipTransferred event raised by the RBFPoolFactory contract.
type RBFPoolFactoryOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_RBFPoolFactory *RBFPoolFactoryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*RBFPoolFactoryOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _RBFPoolFactory.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &RBFPoolFactoryOwnershipTransferredIterator{contract: _RBFPoolFactory.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_RBFPoolFactory *RBFPoolFactoryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *RBFPoolFactoryOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _RBFPoolFactory.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolFactoryOwnershipTransferred)
				if err := _RBFPoolFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_RBFPoolFactory *RBFPoolFactoryFilterer) ParseOwnershipTransferred(log types.Log) (*RBFPoolFactoryOwnershipTransferred, error) {
	event := new(RBFPoolFactoryOwnershipTransferred)
	if err := _RBFPoolFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RBFPoolFactoryPoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the RBFPoolFactory contract.
type RBFPoolFactoryPoolCreatedIterator struct {
	Event *RBFPoolFactoryPoolCreated // Event containing the contract specifics and raw log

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
func (it *RBFPoolFactoryPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RBFPoolFactoryPoolCreated)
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
		it.Event = new(RBFPoolFactoryPoolCreated)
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
func (it *RBFPoolFactoryPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RBFPoolFactoryPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RBFPoolFactoryPoolCreated represents a PoolCreated event raised by the RBFPoolFactory contract.
type RBFPoolFactoryPoolCreated struct {
	PoolAddress      common.Address
	Startup          common.Address
	FundingGoal      *big.Int
	CapMultiplierBps *big.Int
	Duration         *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0x60611117dba3df8bc1ec57b58406e59f2782d88c7538a8b28095441be9053a1b.
//
// Solidity: event PoolCreated(address indexed poolAddress, address indexed startup, uint256 fundingGoal, uint256 capMultiplierBps, uint256 duration)
func (_RBFPoolFactory *RBFPoolFactoryFilterer) FilterPoolCreated(opts *bind.FilterOpts, poolAddress []common.Address, startup []common.Address) (*RBFPoolFactoryPoolCreatedIterator, error) {

	var poolAddressRule []interface{}
	for _, poolAddressItem := range poolAddress {
		poolAddressRule = append(poolAddressRule, poolAddressItem)
	}
	var startupRule []interface{}
	for _, startupItem := range startup {
		startupRule = append(startupRule, startupItem)
	}

	logs, sub, err := _RBFPoolFactory.contract.FilterLogs(opts, "PoolCreated", poolAddressRule, startupRule)
	if err != nil {
		return nil, err
	}
	return &RBFPoolFactoryPoolCreatedIterator{contract: _RBFPoolFactory.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0x60611117dba3df8bc1ec57b58406e59f2782d88c7538a8b28095441be9053a1b.
//
// Solidity: event PoolCreated(address indexed poolAddress, address indexed startup, uint256 fundingGoal, uint256 capMultiplierBps, uint256 duration)
func (_RBFPoolFactory *RBFPoolFactoryFilterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *RBFPoolFactoryPoolCreated, poolAddress []common.Address, startup []common.Address) (event.Subscription, error) {

	var poolAddressRule []interface{}
	for _, poolAddressItem := range poolAddress {
		poolAddressRule = append(poolAddressRule, poolAddressItem)
	}
	var startupRule []interface{}
	for _, startupItem := range startup {
		startupRule = append(startupRule, startupItem)
	}

	logs, sub, err := _RBFPoolFactory.contract.WatchLogs(opts, "PoolCreated", poolAddressRule, startupRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RBFPoolFactoryPoolCreated)
				if err := _RBFPoolFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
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

// ParsePoolCreated is a log parse operation binding the contract event 0x60611117dba3df8bc1ec57b58406e59f2782d88c7538a8b28095441be9053a1b.
//
// Solidity: event PoolCreated(address indexed poolAddress, address indexed startup, uint256 fundingGoal, uint256 capMultiplierBps, uint256 duration)
func (_RBFPoolFactory *RBFPoolFactoryFilterer) ParsePoolCreated(log types.Log) (*RBFPoolFactoryPoolCreated, error) {
	event := new(RBFPoolFactoryPoolCreated)
	if err := _RBFPoolFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
