// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bindings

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

// CounterMetaData contains all meta data concerning the Counter contract.
var CounterMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"initialValue\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maxValue\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"decrement\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"increment\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"incrementBy\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"maxNumber\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"number\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"reset\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setNumber\",\"inputs\":[{\"name\":\"newNumber\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"NumberDecremented\",\"inputs\":[{\"name\":\"newNumber\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"NumberIncremented\",\"inputs\":[{\"name\":\"newNumber\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"NumberReset\",\"inputs\":[],\"anonymous\":false},{\"type\":\"event\",\"name\":\"NumberSet\",\"inputs\":[{\"name\":\"newNumber\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"CounterOverflow\",\"inputs\":[{\"name\":\"current\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"max\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"CounterUnderflow\",\"inputs\":[]}]",
	Bin: "0x60a060405234801561000f575f5ffd5b50604051610812380380610812833981810160405281019061003191906100ed565b80821115610074576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161006b90610185565b60405180910390fd5b815f819055508060808181525050817f9ec8254969d1974eac8c74afb0c03595b4ffe0a1d7ad8a7f82ed31b9c854259160405160405180910390a250506101a3565b5f5ffd5b5f819050919050565b6100cc816100ba565b81146100d6575f5ffd5b50565b5f815190506100e7816100c3565b92915050565b5f5f60408385031215610103576101026100b6565b5b5f610110858286016100d9565b9250506020610121858286016100d9565b9150509250929050565b5f82825260208201905092915050565b7f696e697469616c56616c75652065786365656473206d617856616c75650000005f82015250565b5f61016f601d8361012b565b915061017a8261013b565b602082019050919050565b5f6020820190508181035f83015261019c81610163565b9050919050565b6080516106426101d05f395f81816101e60152818161020a015281816102f8015261032201526106425ff3fe608060405234801561000f575f5ffd5b506004361061007b575f3560e01c80633fb5c1cb116100595780633fb5c1cb146100c35780638381f58a146100df578063d09de08a146100fd578063d826f88f146101075761007b565b806303df179c1461007f5780632baeceb71461009b5780633a4f6999146100a5575b5f5ffd5b610099600480360381019061009491906103f7565b610111565b005b6100a361015f565b005b6100ad6101e4565b6040516100ba9190610431565b60405180910390f35b6100dd60048036038101906100d891906103f7565b610208565b005b6100e76102a1565b6040516100f49190610431565b60405180910390f35b6101056102a6565b005b61010f6102b2565b005b5f8111610153576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161014a906104a4565b60405180910390fd5b61015c816102e6565b50565b5f5f5403610199576040517fcfdc780600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60015f5f82825403925050819055505f547f4db291fcf87b478685700c2361e8b7d159665be1fea4eb3d44a6298037d6c95660016040516101da9190610504565b60405180910390a2565b7f000000000000000000000000000000000000000000000000000000000000000081565b7f000000000000000000000000000000000000000000000000000000000000000081111561026b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161026290610567565b60405180910390fd5b805f81905550807f9ec8254969d1974eac8c74afb0c03595b4ffe0a1d7ad8a7f82ed31b9c854259160405160405180910390a250565b5f5481565b6102b060016102e6565b565b5f5f819055507fc47dad0077521b9a59f876ba84a8c1726da2604db17bbb5cfb7c512d194c491b60405160405180910390a1565b5f815f546102f491906105b2565b90507f000000000000000000000000000000000000000000000000000000000000000081111561037e575f547f00000000000000000000000000000000000000000000000000000000000000006040517fb9a6c24c0000000000000000000000000000000000000000000000000000000081526004016103759291906105e5565b60405180910390fd5b805f81905550807fbc42c645cd2c74c62395050d63570f86d84be6f39d556236d2e5f2a89bf678b6836040516103b49190610431565b60405180910390a25050565b5f5ffd5b5f819050919050565b6103d6816103c4565b81146103e0575f5ffd5b50565b5f813590506103f1816103cd565b92915050565b5f6020828403121561040c5761040b6103c0565b5b5f610419848285016103e3565b91505092915050565b61042b816103c4565b82525050565b5f6020820190506104445f830184610422565b92915050565b5f82825260208201905092915050565b7f616d6f756e74206d7573742062652067726561746572207468616e20300000005f82015250565b5f61048e601d8361044a565b91506104998261045a565b602082019050919050565b5f6020820190508181035f8301526104bb81610482565b9050919050565b5f819050919050565b5f819050919050565b5f6104ee6104e96104e4846104c2565b6104cb565b6103c4565b9050919050565b6104fe816104d4565b82525050565b5f6020820190506105175f8301846104f5565b92915050565b7f6e65774e756d6265722065786365656473206d61784e756d62657200000000005f82015250565b5f610551601b8361044a565b915061055c8261051d565b602082019050919050565b5f6020820190508181035f83015261057e81610545565b9050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f6105bc826103c4565b91506105c7836103c4565b92508282019050808211156105df576105de610585565b5b92915050565b5f6040820190506105f85f830185610422565b6106056020830184610422565b939250505056fea26469706673582212207a3a645f67833c4890099161c270f35188c7e250e04479befb086a7fbb99b44664736f6c63430008270033",
}

// CounterABI is the input ABI used to generate the binding from.
// Deprecated: Use CounterMetaData.ABI instead.
var CounterABI = CounterMetaData.ABI

// CounterBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use CounterMetaData.Bin instead.
var CounterBin = CounterMetaData.Bin

// DeployCounter deploys a new Ethereum contract, binding an instance of Counter to it.
func DeployCounter(auth *bind.TransactOpts, backend bind.ContractBackend, initialValue *big.Int, maxValue *big.Int) (common.Address, *types.Transaction, *Counter, error) {
	parsed, err := CounterMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(CounterBin), backend, initialValue, maxValue)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Counter{CounterCaller: CounterCaller{contract: contract}, CounterTransactor: CounterTransactor{contract: contract}, CounterFilterer: CounterFilterer{contract: contract}}, nil
}

// Counter is an auto generated Go binding around an Ethereum contract.
type Counter struct {
	CounterCaller     // Read-only binding to the contract
	CounterTransactor // Write-only binding to the contract
	CounterFilterer   // Log filterer for contract events
}

// CounterCaller is an auto generated read-only Go binding around an Ethereum contract.
type CounterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CounterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CounterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CounterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CounterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CounterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CounterSession struct {
	Contract     *Counter          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// CounterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CounterCallerSession struct {
	Contract *CounterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// CounterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CounterTransactorSession struct {
	Contract     *CounterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// CounterRaw is an auto generated low-level Go binding around an Ethereum contract.
type CounterRaw struct {
	Contract *Counter // Generic contract binding to access the raw methods on
}

// CounterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CounterCallerRaw struct {
	Contract *CounterCaller // Generic read-only contract binding to access the raw methods on
}

// CounterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CounterTransactorRaw struct {
	Contract *CounterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCounter creates a new instance of Counter, bound to a specific deployed contract.
func NewCounter(address common.Address, backend bind.ContractBackend) (*Counter, error) {
	contract, err := bindCounter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Counter{CounterCaller: CounterCaller{contract: contract}, CounterTransactor: CounterTransactor{contract: contract}, CounterFilterer: CounterFilterer{contract: contract}}, nil
}

// NewCounterCaller creates a new read-only instance of Counter, bound to a specific deployed contract.
func NewCounterCaller(address common.Address, caller bind.ContractCaller) (*CounterCaller, error) {
	contract, err := bindCounter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CounterCaller{contract: contract}, nil
}

// NewCounterTransactor creates a new write-only instance of Counter, bound to a specific deployed contract.
func NewCounterTransactor(address common.Address, transactor bind.ContractTransactor) (*CounterTransactor, error) {
	contract, err := bindCounter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CounterTransactor{contract: contract}, nil
}

// NewCounterFilterer creates a new log filterer instance of Counter, bound to a specific deployed contract.
func NewCounterFilterer(address common.Address, filterer bind.ContractFilterer) (*CounterFilterer, error) {
	contract, err := bindCounter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CounterFilterer{contract: contract}, nil
}

// bindCounter binds a generic wrapper to an already deployed contract.
func bindCounter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CounterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Counter *CounterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Counter.Contract.CounterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Counter *CounterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Counter.Contract.CounterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Counter *CounterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Counter.Contract.CounterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Counter *CounterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Counter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Counter *CounterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Counter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Counter *CounterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Counter.Contract.contract.Transact(opts, method, params...)
}

// MaxNumber is a free data retrieval call binding the contract method 0x3a4f6999.
//
// Solidity: function maxNumber() view returns(uint256)
func (_Counter *CounterCaller) MaxNumber(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Counter.contract.Call(opts, &out, "maxNumber")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxNumber is a free data retrieval call binding the contract method 0x3a4f6999.
//
// Solidity: function maxNumber() view returns(uint256)
func (_Counter *CounterSession) MaxNumber() (*big.Int, error) {
	return _Counter.Contract.MaxNumber(&_Counter.CallOpts)
}

// MaxNumber is a free data retrieval call binding the contract method 0x3a4f6999.
//
// Solidity: function maxNumber() view returns(uint256)
func (_Counter *CounterCallerSession) MaxNumber() (*big.Int, error) {
	return _Counter.Contract.MaxNumber(&_Counter.CallOpts)
}

// Number is a free data retrieval call binding the contract method 0x8381f58a.
//
// Solidity: function number() view returns(uint256)
func (_Counter *CounterCaller) Number(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Counter.contract.Call(opts, &out, "number")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Number is a free data retrieval call binding the contract method 0x8381f58a.
//
// Solidity: function number() view returns(uint256)
func (_Counter *CounterSession) Number() (*big.Int, error) {
	return _Counter.Contract.Number(&_Counter.CallOpts)
}

// Number is a free data retrieval call binding the contract method 0x8381f58a.
//
// Solidity: function number() view returns(uint256)
func (_Counter *CounterCallerSession) Number() (*big.Int, error) {
	return _Counter.Contract.Number(&_Counter.CallOpts)
}

// Decrement is a paid mutator transaction binding the contract method 0x2baeceb7.
//
// Solidity: function decrement() returns()
func (_Counter *CounterTransactor) Decrement(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Counter.contract.Transact(opts, "decrement")
}

// Decrement is a paid mutator transaction binding the contract method 0x2baeceb7.
//
// Solidity: function decrement() returns()
func (_Counter *CounterSession) Decrement() (*types.Transaction, error) {
	return _Counter.Contract.Decrement(&_Counter.TransactOpts)
}

// Decrement is a paid mutator transaction binding the contract method 0x2baeceb7.
//
// Solidity: function decrement() returns()
func (_Counter *CounterTransactorSession) Decrement() (*types.Transaction, error) {
	return _Counter.Contract.Decrement(&_Counter.TransactOpts)
}

// Increment is a paid mutator transaction binding the contract method 0xd09de08a.
//
// Solidity: function increment() returns()
func (_Counter *CounterTransactor) Increment(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Counter.contract.Transact(opts, "increment")
}

// Increment is a paid mutator transaction binding the contract method 0xd09de08a.
//
// Solidity: function increment() returns()
func (_Counter *CounterSession) Increment() (*types.Transaction, error) {
	return _Counter.Contract.Increment(&_Counter.TransactOpts)
}

// Increment is a paid mutator transaction binding the contract method 0xd09de08a.
//
// Solidity: function increment() returns()
func (_Counter *CounterTransactorSession) Increment() (*types.Transaction, error) {
	return _Counter.Contract.Increment(&_Counter.TransactOpts)
}

// IncrementBy is a paid mutator transaction binding the contract method 0x03df179c.
//
// Solidity: function incrementBy(uint256 amount) returns()
func (_Counter *CounterTransactor) IncrementBy(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Counter.contract.Transact(opts, "incrementBy", amount)
}

// IncrementBy is a paid mutator transaction binding the contract method 0x03df179c.
//
// Solidity: function incrementBy(uint256 amount) returns()
func (_Counter *CounterSession) IncrementBy(amount *big.Int) (*types.Transaction, error) {
	return _Counter.Contract.IncrementBy(&_Counter.TransactOpts, amount)
}

// IncrementBy is a paid mutator transaction binding the contract method 0x03df179c.
//
// Solidity: function incrementBy(uint256 amount) returns()
func (_Counter *CounterTransactorSession) IncrementBy(amount *big.Int) (*types.Transaction, error) {
	return _Counter.Contract.IncrementBy(&_Counter.TransactOpts, amount)
}

// Reset is a paid mutator transaction binding the contract method 0xd826f88f.
//
// Solidity: function reset() returns()
func (_Counter *CounterTransactor) Reset(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Counter.contract.Transact(opts, "reset")
}

// Reset is a paid mutator transaction binding the contract method 0xd826f88f.
//
// Solidity: function reset() returns()
func (_Counter *CounterSession) Reset() (*types.Transaction, error) {
	return _Counter.Contract.Reset(&_Counter.TransactOpts)
}

// Reset is a paid mutator transaction binding the contract method 0xd826f88f.
//
// Solidity: function reset() returns()
func (_Counter *CounterTransactorSession) Reset() (*types.Transaction, error) {
	return _Counter.Contract.Reset(&_Counter.TransactOpts)
}

// SetNumber is a paid mutator transaction binding the contract method 0x3fb5c1cb.
//
// Solidity: function setNumber(uint256 newNumber) returns()
func (_Counter *CounterTransactor) SetNumber(opts *bind.TransactOpts, newNumber *big.Int) (*types.Transaction, error) {
	return _Counter.contract.Transact(opts, "setNumber", newNumber)
}

// SetNumber is a paid mutator transaction binding the contract method 0x3fb5c1cb.
//
// Solidity: function setNumber(uint256 newNumber) returns()
func (_Counter *CounterSession) SetNumber(newNumber *big.Int) (*types.Transaction, error) {
	return _Counter.Contract.SetNumber(&_Counter.TransactOpts, newNumber)
}

// SetNumber is a paid mutator transaction binding the contract method 0x3fb5c1cb.
//
// Solidity: function setNumber(uint256 newNumber) returns()
func (_Counter *CounterTransactorSession) SetNumber(newNumber *big.Int) (*types.Transaction, error) {
	return _Counter.Contract.SetNumber(&_Counter.TransactOpts, newNumber)
}

// CounterNumberDecrementedIterator is returned from FilterNumberDecremented and is used to iterate over the raw logs and unpacked data for NumberDecremented events raised by the Counter contract.
type CounterNumberDecrementedIterator struct {
	Event *CounterNumberDecremented // Event containing the contract specifics and raw log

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
func (it *CounterNumberDecrementedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CounterNumberDecremented)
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
		it.Event = new(CounterNumberDecremented)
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
func (it *CounterNumberDecrementedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CounterNumberDecrementedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CounterNumberDecremented represents a NumberDecremented event raised by the Counter contract.
type CounterNumberDecremented struct {
	NewNumber *big.Int
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterNumberDecremented is a free log retrieval operation binding the contract event 0x4db291fcf87b478685700c2361e8b7d159665be1fea4eb3d44a6298037d6c956.
//
// Solidity: event NumberDecremented(uint256 indexed newNumber, uint256 amount)
func (_Counter *CounterFilterer) FilterNumberDecremented(opts *bind.FilterOpts, newNumber []*big.Int) (*CounterNumberDecrementedIterator, error) {

	var newNumberRule []interface{}
	for _, newNumberItem := range newNumber {
		newNumberRule = append(newNumberRule, newNumberItem)
	}

	logs, sub, err := _Counter.contract.FilterLogs(opts, "NumberDecremented", newNumberRule)
	if err != nil {
		return nil, err
	}
	return &CounterNumberDecrementedIterator{contract: _Counter.contract, event: "NumberDecremented", logs: logs, sub: sub}, nil
}

// WatchNumberDecremented is a free log subscription operation binding the contract event 0x4db291fcf87b478685700c2361e8b7d159665be1fea4eb3d44a6298037d6c956.
//
// Solidity: event NumberDecremented(uint256 indexed newNumber, uint256 amount)
func (_Counter *CounterFilterer) WatchNumberDecremented(opts *bind.WatchOpts, sink chan<- *CounterNumberDecremented, newNumber []*big.Int) (event.Subscription, error) {

	var newNumberRule []interface{}
	for _, newNumberItem := range newNumber {
		newNumberRule = append(newNumberRule, newNumberItem)
	}

	logs, sub, err := _Counter.contract.WatchLogs(opts, "NumberDecremented", newNumberRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CounterNumberDecremented)
				if err := _Counter.contract.UnpackLog(event, "NumberDecremented", log); err != nil {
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

// ParseNumberDecremented is a log parse operation binding the contract event 0x4db291fcf87b478685700c2361e8b7d159665be1fea4eb3d44a6298037d6c956.
//
// Solidity: event NumberDecremented(uint256 indexed newNumber, uint256 amount)
func (_Counter *CounterFilterer) ParseNumberDecremented(log types.Log) (*CounterNumberDecremented, error) {
	event := new(CounterNumberDecremented)
	if err := _Counter.contract.UnpackLog(event, "NumberDecremented", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CounterNumberIncrementedIterator is returned from FilterNumberIncremented and is used to iterate over the raw logs and unpacked data for NumberIncremented events raised by the Counter contract.
type CounterNumberIncrementedIterator struct {
	Event *CounterNumberIncremented // Event containing the contract specifics and raw log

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
func (it *CounterNumberIncrementedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CounterNumberIncremented)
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
		it.Event = new(CounterNumberIncremented)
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
func (it *CounterNumberIncrementedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CounterNumberIncrementedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CounterNumberIncremented represents a NumberIncremented event raised by the Counter contract.
type CounterNumberIncremented struct {
	NewNumber *big.Int
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterNumberIncremented is a free log retrieval operation binding the contract event 0xbc42c645cd2c74c62395050d63570f86d84be6f39d556236d2e5f2a89bf678b6.
//
// Solidity: event NumberIncremented(uint256 indexed newNumber, uint256 amount)
func (_Counter *CounterFilterer) FilterNumberIncremented(opts *bind.FilterOpts, newNumber []*big.Int) (*CounterNumberIncrementedIterator, error) {

	var newNumberRule []interface{}
	for _, newNumberItem := range newNumber {
		newNumberRule = append(newNumberRule, newNumberItem)
	}

	logs, sub, err := _Counter.contract.FilterLogs(opts, "NumberIncremented", newNumberRule)
	if err != nil {
		return nil, err
	}
	return &CounterNumberIncrementedIterator{contract: _Counter.contract, event: "NumberIncremented", logs: logs, sub: sub}, nil
}

// WatchNumberIncremented is a free log subscription operation binding the contract event 0xbc42c645cd2c74c62395050d63570f86d84be6f39d556236d2e5f2a89bf678b6.
//
// Solidity: event NumberIncremented(uint256 indexed newNumber, uint256 amount)
func (_Counter *CounterFilterer) WatchNumberIncremented(opts *bind.WatchOpts, sink chan<- *CounterNumberIncremented, newNumber []*big.Int) (event.Subscription, error) {

	var newNumberRule []interface{}
	for _, newNumberItem := range newNumber {
		newNumberRule = append(newNumberRule, newNumberItem)
	}

	logs, sub, err := _Counter.contract.WatchLogs(opts, "NumberIncremented", newNumberRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CounterNumberIncremented)
				if err := _Counter.contract.UnpackLog(event, "NumberIncremented", log); err != nil {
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

// ParseNumberIncremented is a log parse operation binding the contract event 0xbc42c645cd2c74c62395050d63570f86d84be6f39d556236d2e5f2a89bf678b6.
//
// Solidity: event NumberIncremented(uint256 indexed newNumber, uint256 amount)
func (_Counter *CounterFilterer) ParseNumberIncremented(log types.Log) (*CounterNumberIncremented, error) {
	event := new(CounterNumberIncremented)
	if err := _Counter.contract.UnpackLog(event, "NumberIncremented", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CounterNumberResetIterator is returned from FilterNumberReset and is used to iterate over the raw logs and unpacked data for NumberReset events raised by the Counter contract.
type CounterNumberResetIterator struct {
	Event *CounterNumberReset // Event containing the contract specifics and raw log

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
func (it *CounterNumberResetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CounterNumberReset)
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
		it.Event = new(CounterNumberReset)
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
func (it *CounterNumberResetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CounterNumberResetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CounterNumberReset represents a NumberReset event raised by the Counter contract.
type CounterNumberReset struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterNumberReset is a free log retrieval operation binding the contract event 0xc47dad0077521b9a59f876ba84a8c1726da2604db17bbb5cfb7c512d194c491b.
//
// Solidity: event NumberReset()
func (_Counter *CounterFilterer) FilterNumberReset(opts *bind.FilterOpts) (*CounterNumberResetIterator, error) {

	logs, sub, err := _Counter.contract.FilterLogs(opts, "NumberReset")
	if err != nil {
		return nil, err
	}
	return &CounterNumberResetIterator{contract: _Counter.contract, event: "NumberReset", logs: logs, sub: sub}, nil
}

// WatchNumberReset is a free log subscription operation binding the contract event 0xc47dad0077521b9a59f876ba84a8c1726da2604db17bbb5cfb7c512d194c491b.
//
// Solidity: event NumberReset()
func (_Counter *CounterFilterer) WatchNumberReset(opts *bind.WatchOpts, sink chan<- *CounterNumberReset) (event.Subscription, error) {

	logs, sub, err := _Counter.contract.WatchLogs(opts, "NumberReset")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CounterNumberReset)
				if err := _Counter.contract.UnpackLog(event, "NumberReset", log); err != nil {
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

// ParseNumberReset is a log parse operation binding the contract event 0xc47dad0077521b9a59f876ba84a8c1726da2604db17bbb5cfb7c512d194c491b.
//
// Solidity: event NumberReset()
func (_Counter *CounterFilterer) ParseNumberReset(log types.Log) (*CounterNumberReset, error) {
	event := new(CounterNumberReset)
	if err := _Counter.contract.UnpackLog(event, "NumberReset", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CounterNumberSetIterator is returned from FilterNumberSet and is used to iterate over the raw logs and unpacked data for NumberSet events raised by the Counter contract.
type CounterNumberSetIterator struct {
	Event *CounterNumberSet // Event containing the contract specifics and raw log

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
func (it *CounterNumberSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CounterNumberSet)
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
		it.Event = new(CounterNumberSet)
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
func (it *CounterNumberSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CounterNumberSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CounterNumberSet represents a NumberSet event raised by the Counter contract.
type CounterNumberSet struct {
	NewNumber *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterNumberSet is a free log retrieval operation binding the contract event 0x9ec8254969d1974eac8c74afb0c03595b4ffe0a1d7ad8a7f82ed31b9c8542591.
//
// Solidity: event NumberSet(uint256 indexed newNumber)
func (_Counter *CounterFilterer) FilterNumberSet(opts *bind.FilterOpts, newNumber []*big.Int) (*CounterNumberSetIterator, error) {

	var newNumberRule []interface{}
	for _, newNumberItem := range newNumber {
		newNumberRule = append(newNumberRule, newNumberItem)
	}

	logs, sub, err := _Counter.contract.FilterLogs(opts, "NumberSet", newNumberRule)
	if err != nil {
		return nil, err
	}
	return &CounterNumberSetIterator{contract: _Counter.contract, event: "NumberSet", logs: logs, sub: sub}, nil
}

// WatchNumberSet is a free log subscription operation binding the contract event 0x9ec8254969d1974eac8c74afb0c03595b4ffe0a1d7ad8a7f82ed31b9c8542591.
//
// Solidity: event NumberSet(uint256 indexed newNumber)
func (_Counter *CounterFilterer) WatchNumberSet(opts *bind.WatchOpts, sink chan<- *CounterNumberSet, newNumber []*big.Int) (event.Subscription, error) {

	var newNumberRule []interface{}
	for _, newNumberItem := range newNumber {
		newNumberRule = append(newNumberRule, newNumberItem)
	}

	logs, sub, err := _Counter.contract.WatchLogs(opts, "NumberSet", newNumberRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CounterNumberSet)
				if err := _Counter.contract.UnpackLog(event, "NumberSet", log); err != nil {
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

// ParseNumberSet is a log parse operation binding the contract event 0x9ec8254969d1974eac8c74afb0c03595b4ffe0a1d7ad8a7f82ed31b9c8542591.
//
// Solidity: event NumberSet(uint256 indexed newNumber)
func (_Counter *CounterFilterer) ParseNumberSet(log types.Log) (*CounterNumberSet, error) {
	event := new(CounterNumberSet)
	if err := _Counter.contract.UnpackLog(event, "NumberSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
