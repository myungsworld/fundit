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

// CampaignMetaData contains all meta data concerning the Campaign contract.
var CampaignMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_creator\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"_title\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_description\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_goal\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_durationDays\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"contributor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalFunded\",\"type\":\"uint256\"}],\"name\":\"Funded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"contributor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Refunded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"enumCampaign.Status\",\"name\":\"oldStatus\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"enumCampaign.Status\",\"name\":\"newStatus\",\"type\":\"uint8\"}],\"name\":\"StatusChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Withdrawn\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"contributions\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"contributors\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"creator\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deadline\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"description\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fund\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getContributorCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSummary\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"_creator\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"_title\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_goal\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_totalFunded\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_contributorCount\",\"type\":\"uint256\"},{\"internalType\":\"enumCampaign.Status\",\"name\":\"_status\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"goal\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"progressPercent\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"refund\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"status\",\"outputs\":[{\"internalType\":\"enumCampaign.Status\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"timeLeft\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"title\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalFunded\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561000f575f5ffd5b5060405161114538038061114583398101604081905261002e9161022c565b6001600160a01b0385166100895760405162461bcd60e51b815260206004820152601760248201527f496e76616c69642063726561746f72206164647265737300000000000000000060448201526064015b60405180910390fd5b5f82116100d85760405162461bcd60e51b815260206004820152601b60248201527f476f616c206d7573742062652067726561746572207468616e203000000000006044820152606401610080565b5f81116101275760405162461bcd60e51b815260206004820152601f60248201527f4475726174696f6e206d7573742062652067726561746572207468616e2030006044820152606401610080565b5f80546001600160a01b0319166001600160a01b038716179055600161014d858261034f565b50600261015a848261034f565b50600382905561016d8162015180610421565b610177904261043e565b60045550506006805460ff1916905550610451915050565b634e487b7160e01b5f52604160045260245ffd5b5f82601f8301126101b2575f5ffd5b81516001600160401b038111156101cb576101cb61018f565b604051601f8201601f19908116603f011681016001600160401b03811182821017156101f9576101f961018f565b604052818152838201602001851015610210575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f5f5f5f60a08688031215610240575f5ffd5b85516001600160a01b0381168114610256575f5ffd5b60208701519095506001600160401b03811115610271575f5ffd5b61027d888289016101a3565b604088015190955090506001600160401b0381111561029a575f5ffd5b6102a6888289016101a3565b606088015160809098015196999598509695949350505050565b600181811c908216806102d457607f821691505b6020821081036102f257634e487b7160e01b5f52602260045260245ffd5b50919050565b601f82111561034a578282111561034a57805f5260205f20601f840160051c602085101561032357505f5b90810190601f840160051c035f5b81811015610346575f83820155600101610331565b5050505b505050565b81516001600160401b038111156103685761036861018f565b61037c8161037684546102c0565b846102f8565b6020601f8211600181146103ae575f83156103975750848201515b5f19600385901b1c1916600184901b178455610406565b5f84815260208120601f198516915b828110156103dd57878501518255602094850194600190920191016103bd565b50848210156103fa57868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b634e487b7160e01b5f52601160045260245ffd5b80820281158282048414176104385761043861040d565b92915050565b808201808211156104385761043861040d565b610ce78061045e5f395ff3fe6080604052600436106100ef575f3560e01c80634051ddac116100875780637284e416116100575780637284e41614610270578063ad044f4914610284578063b60d428814610299578063c7e98f26146102a1575f5ffd5b80634051ddac146101e957806342e94c90146102105780634a79d50c1461023b578063590e1ae31461025c575f5ffd5b806329dcb0cf116100c257806329dcb0cf1461018a5780633cb5d1001461019f5780633ccfd60b146101be57806340193883146101d4575f5ffd5b806302d05d3f146100f35780631300a6d11461012e578063200d2ed214610150578063253da8bd14610176575b5f5ffd5b3480156100fe575f5ffd5b505f54610111906001600160a01b031681565b6040516001600160a01b0390911681526020015b60405180910390f35b348015610139575f5ffd5b506101426102b5565b604051908152602001610125565b34801561015b575f5ffd5b506006546101699060ff1681565b6040516101259190610b00565b348015610181575f5ffd5b50600854610142565b348015610195575f5ffd5b5061014260045481565b3480156101aa575f5ffd5b506101116101b9366004610b14565b6102d7565b3480156101c9575f5ffd5b506101d26102ff565b005b3480156101df575f5ffd5b5061014260035481565b3480156101f4575f5ffd5b506101fd610511565b6040516101259796959493929190610b59565b34801561021b575f5ffd5b5061014261022a366004610baf565b60076020525f908152604090205481565b348015610246575f5ffd5b5061024f6105ee565b6040516101259190610bdc565b348015610267575f5ffd5b506101d261067a565b34801561027b575f5ffd5b5061024f610860565b34801561028f575f5ffd5b5061014260055481565b6101d261086d565b3480156102ac575f5ffd5b50610142610a3d565b5f60045442106102c457505f90565b426004546102d29190610c02565b905090565b600881815481106102e6575f80fd5b5f918252602090912001546001600160a01b0316905081565b5f546001600160a01b0316331461035d5760405162461bcd60e51b815260206004820152601960248201527f4f6e6c792063726561746f722063616e2077697468647261770000000000000060448201526064015b60405180910390fd5b600160065460ff16600381111561037657610376610acc565b148061039357506004544210158015610393575060035460055410155b6103d25760405162461bcd60e51b815260206004820152601060248201526f11dbd85b081b9bdd081c995858da195960821b6044820152606401610354565b600360065460ff1660038111156103eb576103eb610acc565b0361042c5760405162461bcd60e51b815260206004820152601160248201527020b63932b0b23c903bb4ba34323930bbb760791b6044820152606401610354565b6005546104396003610a67565b5f80546040516001600160a01b039091169083908381818185875af1925050503d805f8114610483576040519150601f19603f3d011682016040523d82523d5f602084013e610488565b606091505b50509050806104cb5760405162461bcd60e51b815260206004820152600f60248201526e151c985b9cd9995c8819985a5b1959608a1b6044820152606401610354565b5f546040518381526001600160a01b03909116907f7084f5476618d8e60b11ef0d7d3f06914655adb8793e28ff7f018d4c76d505d5906020015b60405180910390a25050565b5f60605f5f5f5f5f5f5f9054906101000a90046001600160a01b0316600160035460045460055460088054905060065f9054906101000a900460ff1685805461055990610c15565b80601f016020809104026020016040519081016040528092919081815260200182805461058590610c15565b80156105d05780601f106105a7576101008083540402835291602001916105d0565b820191905f5260205f20905b8154815290600101906020018083116105b357829003601f168201915b50505050509550965096509650965096509650965090919293949596565b600180546105fb90610c15565b80601f016020809104026020016040519081016040528092919081815260200182805461062790610c15565b80156106725780601f1061064957610100808354040283529160200191610672565b820191905f5260205f20905b81548152906001019060200180831161065557829003601f168201915b505050505081565b6004544210156106c15760405162461bcd60e51b815260206004820152601260248201527110d85b5c185a59db881b9bdd08195b99195960721b6044820152606401610354565b600354600554106107145760405162461bcd60e51b815260206004820152601b60248201527f476f616c2077617320726561636865642c206e6f20726566756e6400000000006044820152606401610354565b335f9081526007602052604090205461076f5760405162461bcd60e51b815260206004820152601960248201527f4e6f20636f6e747269627574696f6e20746f20726566756e64000000000000006044820152606401610354565b5f60065460ff16600381111561078757610787610acc565b03610796576107966002610a67565b335f81815260076020526040808220805490839055905190929083908381818185875af1925050503d805f81146107e8576040519150601f19603f3d011682016040523d82523d5f602084013e6107ed565b606091505b505090508061082e5760405162461bcd60e51b815260206004820152600d60248201526c1499599d5b990819985a5b1959609a1b6044820152606401610354565b60405182815233907fd7dee2702d63ad89917b6a4da9981c90c4d24f8c2bdfd64c604ecae57d8d065190602001610505565b600280546105fb90610c15565b5f60065460ff16600381111561088557610885610acc565b146108cb5760405162461bcd60e51b815260206004820152601660248201527543616d706169676e206973206e6f742061637469766560501b6044820152606401610354565b60045442106109115760405162461bcd60e51b815260206004820152601260248201527110d85b5c185a59db881a185cc8195b99195960721b6044820152606401610354565b5f34116109505760405162461bcd60e51b815260206004820152600d60248201526c09aeae6e840e6cadcc8408aa89609b1b6044820152606401610354565b335f9081526007602052604081205490036109a757600880546001810182555f919091527ff3f7a9fe364faab93b216da50a3214154f22a0a2b415b23a84c8169e8b636ee30180546001600160a01b031916331790555b335f90815260076020526040812080543492906109c5908490610c4d565b925050819055503460055f8282546109dd9190610c4d565b909155505060055460405133917fcd909ec339185c4598a4096e174308fbdf136d117f230960f873a2f2e81f63af91610a1e91348252602082015260400190565b60405180910390a260035460055410610a3b57610a3b6001610a67565b565b5f6003545f03610a4c57505f90565b600354600554610a5d906064610c60565b6102d29190610c77565b6006805460ff811691839160ff19166001836003811115610a8a57610a8a610acc565b02179055507fe1377aa21d49fa10bb9ece6a0cd4f75597a90a80c3750f7f7674967f49ab9a628183604051610ac0929190610c96565b60405180910390a15050565b634e487b7160e01b5f52602160045260245ffd5b60048110610afc57634e487b7160e01b5f52602160045260245ffd5b9052565b60208101610b0e8284610ae0565b92915050565b5f60208284031215610b24575f5ffd5b5035919050565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b6001600160a01b038816815260e0602082018190525f90610b7c90830189610b2b565b90508660408301528560608301528460808301528360a0830152610ba360c0830184610ae0565b98975050505050505050565b5f60208284031215610bbf575f5ffd5b81356001600160a01b0381168114610bd5575f5ffd5b9392505050565b602081525f610bd56020830184610b2b565b634e487b7160e01b5f52601160045260245ffd5b81810381811115610b0e57610b0e610bee565b600181811c90821680610c2957607f821691505b602082108103610c4757634e487b7160e01b5f52602260045260245ffd5b50919050565b80820180821115610b0e57610b0e610bee565b8082028115828204841417610b0e57610b0e610bee565b5f82610c9157634e487b7160e01b5f52601260045260245ffd5b500490565b60408101610ca48285610ae0565b610bd56020830184610ae056fea264697066735822122072ad835b75ce061089b6a119bec5270e70f8f8a19e573cdacbf544a9e6fdd88564736f6c63430008210033",
}

// CampaignABI is the input ABI used to generate the binding from.
// Deprecated: Use CampaignMetaData.ABI instead.
var CampaignABI = CampaignMetaData.ABI

// CampaignBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use CampaignMetaData.Bin instead.
var CampaignBin = CampaignMetaData.Bin

// DeployCampaign deploys a new Ethereum contract, binding an instance of Campaign to it.
func DeployCampaign(auth *bind.TransactOpts, backend bind.ContractBackend, _creator common.Address, _title string, _description string, _goal *big.Int, _durationDays *big.Int) (common.Address, *types.Transaction, *Campaign, error) {
	parsed, err := CampaignMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(CampaignBin), backend, _creator, _title, _description, _goal, _durationDays)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Campaign{CampaignCaller: CampaignCaller{contract: contract}, CampaignTransactor: CampaignTransactor{contract: contract}, CampaignFilterer: CampaignFilterer{contract: contract}}, nil
}

// Campaign is an auto generated Go binding around an Ethereum contract.
type Campaign struct {
	CampaignCaller     // Read-only binding to the contract
	CampaignTransactor // Write-only binding to the contract
	CampaignFilterer   // Log filterer for contract events
}

// CampaignCaller is an auto generated read-only Go binding around an Ethereum contract.
type CampaignCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CampaignTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CampaignTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CampaignFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CampaignFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CampaignSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CampaignSession struct {
	Contract     *Campaign         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// CampaignCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CampaignCallerSession struct {
	Contract *CampaignCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// CampaignTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CampaignTransactorSession struct {
	Contract     *CampaignTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// CampaignRaw is an auto generated low-level Go binding around an Ethereum contract.
type CampaignRaw struct {
	Contract *Campaign // Generic contract binding to access the raw methods on
}

// CampaignCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CampaignCallerRaw struct {
	Contract *CampaignCaller // Generic read-only contract binding to access the raw methods on
}

// CampaignTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CampaignTransactorRaw struct {
	Contract *CampaignTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCampaign creates a new instance of Campaign, bound to a specific deployed contract.
func NewCampaign(address common.Address, backend bind.ContractBackend) (*Campaign, error) {
	contract, err := bindCampaign(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Campaign{CampaignCaller: CampaignCaller{contract: contract}, CampaignTransactor: CampaignTransactor{contract: contract}, CampaignFilterer: CampaignFilterer{contract: contract}}, nil
}

// NewCampaignCaller creates a new read-only instance of Campaign, bound to a specific deployed contract.
func NewCampaignCaller(address common.Address, caller bind.ContractCaller) (*CampaignCaller, error) {
	contract, err := bindCampaign(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CampaignCaller{contract: contract}, nil
}

// NewCampaignTransactor creates a new write-only instance of Campaign, bound to a specific deployed contract.
func NewCampaignTransactor(address common.Address, transactor bind.ContractTransactor) (*CampaignTransactor, error) {
	contract, err := bindCampaign(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CampaignTransactor{contract: contract}, nil
}

// NewCampaignFilterer creates a new log filterer instance of Campaign, bound to a specific deployed contract.
func NewCampaignFilterer(address common.Address, filterer bind.ContractFilterer) (*CampaignFilterer, error) {
	contract, err := bindCampaign(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CampaignFilterer{contract: contract}, nil
}

// bindCampaign binds a generic wrapper to an already deployed contract.
func bindCampaign(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CampaignMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Campaign *CampaignRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Campaign.Contract.CampaignCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Campaign *CampaignRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Campaign.Contract.CampaignTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Campaign *CampaignRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Campaign.Contract.CampaignTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Campaign *CampaignCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Campaign.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Campaign *CampaignTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Campaign.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Campaign *CampaignTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Campaign.Contract.contract.Transact(opts, method, params...)
}

// Contributions is a free data retrieval call binding the contract method 0x42e94c90.
//
// Solidity: function contributions(address ) view returns(uint256)
func (_Campaign *CampaignCaller) Contributions(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Campaign.contract.Call(opts, &out, "contributions", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Contributions is a free data retrieval call binding the contract method 0x42e94c90.
//
// Solidity: function contributions(address ) view returns(uint256)
func (_Campaign *CampaignSession) Contributions(arg0 common.Address) (*big.Int, error) {
	return _Campaign.Contract.Contributions(&_Campaign.CallOpts, arg0)
}

// Contributions is a free data retrieval call binding the contract method 0x42e94c90.
//
// Solidity: function contributions(address ) view returns(uint256)
func (_Campaign *CampaignCallerSession) Contributions(arg0 common.Address) (*big.Int, error) {
	return _Campaign.Contract.Contributions(&_Campaign.CallOpts, arg0)
}

// Contributors is a free data retrieval call binding the contract method 0x3cb5d100.
//
// Solidity: function contributors(uint256 ) view returns(address)
func (_Campaign *CampaignCaller) Contributors(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _Campaign.contract.Call(opts, &out, "contributors", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Contributors is a free data retrieval call binding the contract method 0x3cb5d100.
//
// Solidity: function contributors(uint256 ) view returns(address)
func (_Campaign *CampaignSession) Contributors(arg0 *big.Int) (common.Address, error) {
	return _Campaign.Contract.Contributors(&_Campaign.CallOpts, arg0)
}

// Contributors is a free data retrieval call binding the contract method 0x3cb5d100.
//
// Solidity: function contributors(uint256 ) view returns(address)
func (_Campaign *CampaignCallerSession) Contributors(arg0 *big.Int) (common.Address, error) {
	return _Campaign.Contract.Contributors(&_Campaign.CallOpts, arg0)
}

// Creator is a free data retrieval call binding the contract method 0x02d05d3f.
//
// Solidity: function creator() view returns(address)
func (_Campaign *CampaignCaller) Creator(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Campaign.contract.Call(opts, &out, "creator")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Creator is a free data retrieval call binding the contract method 0x02d05d3f.
//
// Solidity: function creator() view returns(address)
func (_Campaign *CampaignSession) Creator() (common.Address, error) {
	return _Campaign.Contract.Creator(&_Campaign.CallOpts)
}

// Creator is a free data retrieval call binding the contract method 0x02d05d3f.
//
// Solidity: function creator() view returns(address)
func (_Campaign *CampaignCallerSession) Creator() (common.Address, error) {
	return _Campaign.Contract.Creator(&_Campaign.CallOpts)
}

// Deadline is a free data retrieval call binding the contract method 0x29dcb0cf.
//
// Solidity: function deadline() view returns(uint256)
func (_Campaign *CampaignCaller) Deadline(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Campaign.contract.Call(opts, &out, "deadline")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Deadline is a free data retrieval call binding the contract method 0x29dcb0cf.
//
// Solidity: function deadline() view returns(uint256)
func (_Campaign *CampaignSession) Deadline() (*big.Int, error) {
	return _Campaign.Contract.Deadline(&_Campaign.CallOpts)
}

// Deadline is a free data retrieval call binding the contract method 0x29dcb0cf.
//
// Solidity: function deadline() view returns(uint256)
func (_Campaign *CampaignCallerSession) Deadline() (*big.Int, error) {
	return _Campaign.Contract.Deadline(&_Campaign.CallOpts)
}

// Description is a free data retrieval call binding the contract method 0x7284e416.
//
// Solidity: function description() view returns(string)
func (_Campaign *CampaignCaller) Description(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Campaign.contract.Call(opts, &out, "description")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Description is a free data retrieval call binding the contract method 0x7284e416.
//
// Solidity: function description() view returns(string)
func (_Campaign *CampaignSession) Description() (string, error) {
	return _Campaign.Contract.Description(&_Campaign.CallOpts)
}

// Description is a free data retrieval call binding the contract method 0x7284e416.
//
// Solidity: function description() view returns(string)
func (_Campaign *CampaignCallerSession) Description() (string, error) {
	return _Campaign.Contract.Description(&_Campaign.CallOpts)
}

// GetContributorCount is a free data retrieval call binding the contract method 0x253da8bd.
//
// Solidity: function getContributorCount() view returns(uint256)
func (_Campaign *CampaignCaller) GetContributorCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Campaign.contract.Call(opts, &out, "getContributorCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetContributorCount is a free data retrieval call binding the contract method 0x253da8bd.
//
// Solidity: function getContributorCount() view returns(uint256)
func (_Campaign *CampaignSession) GetContributorCount() (*big.Int, error) {
	return _Campaign.Contract.GetContributorCount(&_Campaign.CallOpts)
}

// GetContributorCount is a free data retrieval call binding the contract method 0x253da8bd.
//
// Solidity: function getContributorCount() view returns(uint256)
func (_Campaign *CampaignCallerSession) GetContributorCount() (*big.Int, error) {
	return _Campaign.Contract.GetContributorCount(&_Campaign.CallOpts)
}

// GetSummary is a free data retrieval call binding the contract method 0x4051ddac.
//
// Solidity: function getSummary() view returns(address _creator, string _title, uint256 _goal, uint256 _deadline, uint256 _totalFunded, uint256 _contributorCount, uint8 _status)
func (_Campaign *CampaignCaller) GetSummary(opts *bind.CallOpts) (struct {
	Creator          common.Address
	Title            string
	Goal             *big.Int
	Deadline         *big.Int
	TotalFunded      *big.Int
	ContributorCount *big.Int
	Status           uint8
}, error) {
	var out []interface{}
	err := _Campaign.contract.Call(opts, &out, "getSummary")

	outstruct := new(struct {
		Creator          common.Address
		Title            string
		Goal             *big.Int
		Deadline         *big.Int
		TotalFunded      *big.Int
		ContributorCount *big.Int
		Status           uint8
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Creator = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Title = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Goal = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Deadline = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.TotalFunded = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.ContributorCount = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	outstruct.Status = *abi.ConvertType(out[6], new(uint8)).(*uint8)

	return *outstruct, err

}

// GetSummary is a free data retrieval call binding the contract method 0x4051ddac.
//
// Solidity: function getSummary() view returns(address _creator, string _title, uint256 _goal, uint256 _deadline, uint256 _totalFunded, uint256 _contributorCount, uint8 _status)
func (_Campaign *CampaignSession) GetSummary() (struct {
	Creator          common.Address
	Title            string
	Goal             *big.Int
	Deadline         *big.Int
	TotalFunded      *big.Int
	ContributorCount *big.Int
	Status           uint8
}, error) {
	return _Campaign.Contract.GetSummary(&_Campaign.CallOpts)
}

// GetSummary is a free data retrieval call binding the contract method 0x4051ddac.
//
// Solidity: function getSummary() view returns(address _creator, string _title, uint256 _goal, uint256 _deadline, uint256 _totalFunded, uint256 _contributorCount, uint8 _status)
func (_Campaign *CampaignCallerSession) GetSummary() (struct {
	Creator          common.Address
	Title            string
	Goal             *big.Int
	Deadline         *big.Int
	TotalFunded      *big.Int
	ContributorCount *big.Int
	Status           uint8
}, error) {
	return _Campaign.Contract.GetSummary(&_Campaign.CallOpts)
}

// Goal is a free data retrieval call binding the contract method 0x40193883.
//
// Solidity: function goal() view returns(uint256)
func (_Campaign *CampaignCaller) Goal(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Campaign.contract.Call(opts, &out, "goal")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Goal is a free data retrieval call binding the contract method 0x40193883.
//
// Solidity: function goal() view returns(uint256)
func (_Campaign *CampaignSession) Goal() (*big.Int, error) {
	return _Campaign.Contract.Goal(&_Campaign.CallOpts)
}

// Goal is a free data retrieval call binding the contract method 0x40193883.
//
// Solidity: function goal() view returns(uint256)
func (_Campaign *CampaignCallerSession) Goal() (*big.Int, error) {
	return _Campaign.Contract.Goal(&_Campaign.CallOpts)
}

// ProgressPercent is a free data retrieval call binding the contract method 0xc7e98f26.
//
// Solidity: function progressPercent() view returns(uint256)
func (_Campaign *CampaignCaller) ProgressPercent(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Campaign.contract.Call(opts, &out, "progressPercent")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProgressPercent is a free data retrieval call binding the contract method 0xc7e98f26.
//
// Solidity: function progressPercent() view returns(uint256)
func (_Campaign *CampaignSession) ProgressPercent() (*big.Int, error) {
	return _Campaign.Contract.ProgressPercent(&_Campaign.CallOpts)
}

// ProgressPercent is a free data retrieval call binding the contract method 0xc7e98f26.
//
// Solidity: function progressPercent() view returns(uint256)
func (_Campaign *CampaignCallerSession) ProgressPercent() (*big.Int, error) {
	return _Campaign.Contract.ProgressPercent(&_Campaign.CallOpts)
}

// Status is a free data retrieval call binding the contract method 0x200d2ed2.
//
// Solidity: function status() view returns(uint8)
func (_Campaign *CampaignCaller) Status(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _Campaign.contract.Call(opts, &out, "status")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Status is a free data retrieval call binding the contract method 0x200d2ed2.
//
// Solidity: function status() view returns(uint8)
func (_Campaign *CampaignSession) Status() (uint8, error) {
	return _Campaign.Contract.Status(&_Campaign.CallOpts)
}

// Status is a free data retrieval call binding the contract method 0x200d2ed2.
//
// Solidity: function status() view returns(uint8)
func (_Campaign *CampaignCallerSession) Status() (uint8, error) {
	return _Campaign.Contract.Status(&_Campaign.CallOpts)
}

// TimeLeft is a free data retrieval call binding the contract method 0x1300a6d1.
//
// Solidity: function timeLeft() view returns(uint256)
func (_Campaign *CampaignCaller) TimeLeft(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Campaign.contract.Call(opts, &out, "timeLeft")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TimeLeft is a free data retrieval call binding the contract method 0x1300a6d1.
//
// Solidity: function timeLeft() view returns(uint256)
func (_Campaign *CampaignSession) TimeLeft() (*big.Int, error) {
	return _Campaign.Contract.TimeLeft(&_Campaign.CallOpts)
}

// TimeLeft is a free data retrieval call binding the contract method 0x1300a6d1.
//
// Solidity: function timeLeft() view returns(uint256)
func (_Campaign *CampaignCallerSession) TimeLeft() (*big.Int, error) {
	return _Campaign.Contract.TimeLeft(&_Campaign.CallOpts)
}

// Title is a free data retrieval call binding the contract method 0x4a79d50c.
//
// Solidity: function title() view returns(string)
func (_Campaign *CampaignCaller) Title(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Campaign.contract.Call(opts, &out, "title")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Title is a free data retrieval call binding the contract method 0x4a79d50c.
//
// Solidity: function title() view returns(string)
func (_Campaign *CampaignSession) Title() (string, error) {
	return _Campaign.Contract.Title(&_Campaign.CallOpts)
}

// Title is a free data retrieval call binding the contract method 0x4a79d50c.
//
// Solidity: function title() view returns(string)
func (_Campaign *CampaignCallerSession) Title() (string, error) {
	return _Campaign.Contract.Title(&_Campaign.CallOpts)
}

// TotalFunded is a free data retrieval call binding the contract method 0xad044f49.
//
// Solidity: function totalFunded() view returns(uint256)
func (_Campaign *CampaignCaller) TotalFunded(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Campaign.contract.Call(opts, &out, "totalFunded")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalFunded is a free data retrieval call binding the contract method 0xad044f49.
//
// Solidity: function totalFunded() view returns(uint256)
func (_Campaign *CampaignSession) TotalFunded() (*big.Int, error) {
	return _Campaign.Contract.TotalFunded(&_Campaign.CallOpts)
}

// TotalFunded is a free data retrieval call binding the contract method 0xad044f49.
//
// Solidity: function totalFunded() view returns(uint256)
func (_Campaign *CampaignCallerSession) TotalFunded() (*big.Int, error) {
	return _Campaign.Contract.TotalFunded(&_Campaign.CallOpts)
}

// Fund is a paid mutator transaction binding the contract method 0xb60d4288.
//
// Solidity: function fund() payable returns()
func (_Campaign *CampaignTransactor) Fund(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Campaign.contract.Transact(opts, "fund")
}

// Fund is a paid mutator transaction binding the contract method 0xb60d4288.
//
// Solidity: function fund() payable returns()
func (_Campaign *CampaignSession) Fund() (*types.Transaction, error) {
	return _Campaign.Contract.Fund(&_Campaign.TransactOpts)
}

// Fund is a paid mutator transaction binding the contract method 0xb60d4288.
//
// Solidity: function fund() payable returns()
func (_Campaign *CampaignTransactorSession) Fund() (*types.Transaction, error) {
	return _Campaign.Contract.Fund(&_Campaign.TransactOpts)
}

// Refund is a paid mutator transaction binding the contract method 0x590e1ae3.
//
// Solidity: function refund() returns()
func (_Campaign *CampaignTransactor) Refund(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Campaign.contract.Transact(opts, "refund")
}

// Refund is a paid mutator transaction binding the contract method 0x590e1ae3.
//
// Solidity: function refund() returns()
func (_Campaign *CampaignSession) Refund() (*types.Transaction, error) {
	return _Campaign.Contract.Refund(&_Campaign.TransactOpts)
}

// Refund is a paid mutator transaction binding the contract method 0x590e1ae3.
//
// Solidity: function refund() returns()
func (_Campaign *CampaignTransactorSession) Refund() (*types.Transaction, error) {
	return _Campaign.Contract.Refund(&_Campaign.TransactOpts)
}

// Withdraw is a paid mutator transaction binding the contract method 0x3ccfd60b.
//
// Solidity: function withdraw() returns()
func (_Campaign *CampaignTransactor) Withdraw(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Campaign.contract.Transact(opts, "withdraw")
}

// Withdraw is a paid mutator transaction binding the contract method 0x3ccfd60b.
//
// Solidity: function withdraw() returns()
func (_Campaign *CampaignSession) Withdraw() (*types.Transaction, error) {
	return _Campaign.Contract.Withdraw(&_Campaign.TransactOpts)
}

// Withdraw is a paid mutator transaction binding the contract method 0x3ccfd60b.
//
// Solidity: function withdraw() returns()
func (_Campaign *CampaignTransactorSession) Withdraw() (*types.Transaction, error) {
	return _Campaign.Contract.Withdraw(&_Campaign.TransactOpts)
}

// CampaignFundedIterator is returned from FilterFunded and is used to iterate over the raw logs and unpacked data for Funded events raised by the Campaign contract.
type CampaignFundedIterator struct {
	Event *CampaignFunded // Event containing the contract specifics and raw log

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
func (it *CampaignFundedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CampaignFunded)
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
		it.Event = new(CampaignFunded)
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
func (it *CampaignFundedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CampaignFundedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CampaignFunded represents a Funded event raised by the Campaign contract.
type CampaignFunded struct {
	Contributor common.Address
	Amount      *big.Int
	TotalFunded *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterFunded is a free log retrieval operation binding the contract event 0xcd909ec339185c4598a4096e174308fbdf136d117f230960f873a2f2e81f63af.
//
// Solidity: event Funded(address indexed contributor, uint256 amount, uint256 totalFunded)
func (_Campaign *CampaignFilterer) FilterFunded(opts *bind.FilterOpts, contributor []common.Address) (*CampaignFundedIterator, error) {

	var contributorRule []interface{}
	for _, contributorItem := range contributor {
		contributorRule = append(contributorRule, contributorItem)
	}

	logs, sub, err := _Campaign.contract.FilterLogs(opts, "Funded", contributorRule)
	if err != nil {
		return nil, err
	}
	return &CampaignFundedIterator{contract: _Campaign.contract, event: "Funded", logs: logs, sub: sub}, nil
}

// WatchFunded is a free log subscription operation binding the contract event 0xcd909ec339185c4598a4096e174308fbdf136d117f230960f873a2f2e81f63af.
//
// Solidity: event Funded(address indexed contributor, uint256 amount, uint256 totalFunded)
func (_Campaign *CampaignFilterer) WatchFunded(opts *bind.WatchOpts, sink chan<- *CampaignFunded, contributor []common.Address) (event.Subscription, error) {

	var contributorRule []interface{}
	for _, contributorItem := range contributor {
		contributorRule = append(contributorRule, contributorItem)
	}

	logs, sub, err := _Campaign.contract.WatchLogs(opts, "Funded", contributorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CampaignFunded)
				if err := _Campaign.contract.UnpackLog(event, "Funded", log); err != nil {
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

// ParseFunded is a log parse operation binding the contract event 0xcd909ec339185c4598a4096e174308fbdf136d117f230960f873a2f2e81f63af.
//
// Solidity: event Funded(address indexed contributor, uint256 amount, uint256 totalFunded)
func (_Campaign *CampaignFilterer) ParseFunded(log types.Log) (*CampaignFunded, error) {
	event := new(CampaignFunded)
	if err := _Campaign.contract.UnpackLog(event, "Funded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CampaignRefundedIterator is returned from FilterRefunded and is used to iterate over the raw logs and unpacked data for Refunded events raised by the Campaign contract.
type CampaignRefundedIterator struct {
	Event *CampaignRefunded // Event containing the contract specifics and raw log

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
func (it *CampaignRefundedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CampaignRefunded)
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
		it.Event = new(CampaignRefunded)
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
func (it *CampaignRefundedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CampaignRefundedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CampaignRefunded represents a Refunded event raised by the Campaign contract.
type CampaignRefunded struct {
	Contributor common.Address
	Amount      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRefunded is a free log retrieval operation binding the contract event 0xd7dee2702d63ad89917b6a4da9981c90c4d24f8c2bdfd64c604ecae57d8d0651.
//
// Solidity: event Refunded(address indexed contributor, uint256 amount)
func (_Campaign *CampaignFilterer) FilterRefunded(opts *bind.FilterOpts, contributor []common.Address) (*CampaignRefundedIterator, error) {

	var contributorRule []interface{}
	for _, contributorItem := range contributor {
		contributorRule = append(contributorRule, contributorItem)
	}

	logs, sub, err := _Campaign.contract.FilterLogs(opts, "Refunded", contributorRule)
	if err != nil {
		return nil, err
	}
	return &CampaignRefundedIterator{contract: _Campaign.contract, event: "Refunded", logs: logs, sub: sub}, nil
}

// WatchRefunded is a free log subscription operation binding the contract event 0xd7dee2702d63ad89917b6a4da9981c90c4d24f8c2bdfd64c604ecae57d8d0651.
//
// Solidity: event Refunded(address indexed contributor, uint256 amount)
func (_Campaign *CampaignFilterer) WatchRefunded(opts *bind.WatchOpts, sink chan<- *CampaignRefunded, contributor []common.Address) (event.Subscription, error) {

	var contributorRule []interface{}
	for _, contributorItem := range contributor {
		contributorRule = append(contributorRule, contributorItem)
	}

	logs, sub, err := _Campaign.contract.WatchLogs(opts, "Refunded", contributorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CampaignRefunded)
				if err := _Campaign.contract.UnpackLog(event, "Refunded", log); err != nil {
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

// ParseRefunded is a log parse operation binding the contract event 0xd7dee2702d63ad89917b6a4da9981c90c4d24f8c2bdfd64c604ecae57d8d0651.
//
// Solidity: event Refunded(address indexed contributor, uint256 amount)
func (_Campaign *CampaignFilterer) ParseRefunded(log types.Log) (*CampaignRefunded, error) {
	event := new(CampaignRefunded)
	if err := _Campaign.contract.UnpackLog(event, "Refunded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CampaignStatusChangedIterator is returned from FilterStatusChanged and is used to iterate over the raw logs and unpacked data for StatusChanged events raised by the Campaign contract.
type CampaignStatusChangedIterator struct {
	Event *CampaignStatusChanged // Event containing the contract specifics and raw log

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
func (it *CampaignStatusChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CampaignStatusChanged)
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
		it.Event = new(CampaignStatusChanged)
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
func (it *CampaignStatusChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CampaignStatusChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CampaignStatusChanged represents a StatusChanged event raised by the Campaign contract.
type CampaignStatusChanged struct {
	OldStatus uint8
	NewStatus uint8
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterStatusChanged is a free log retrieval operation binding the contract event 0xe1377aa21d49fa10bb9ece6a0cd4f75597a90a80c3750f7f7674967f49ab9a62.
//
// Solidity: event StatusChanged(uint8 oldStatus, uint8 newStatus)
func (_Campaign *CampaignFilterer) FilterStatusChanged(opts *bind.FilterOpts) (*CampaignStatusChangedIterator, error) {

	logs, sub, err := _Campaign.contract.FilterLogs(opts, "StatusChanged")
	if err != nil {
		return nil, err
	}
	return &CampaignStatusChangedIterator{contract: _Campaign.contract, event: "StatusChanged", logs: logs, sub: sub}, nil
}

// WatchStatusChanged is a free log subscription operation binding the contract event 0xe1377aa21d49fa10bb9ece6a0cd4f75597a90a80c3750f7f7674967f49ab9a62.
//
// Solidity: event StatusChanged(uint8 oldStatus, uint8 newStatus)
func (_Campaign *CampaignFilterer) WatchStatusChanged(opts *bind.WatchOpts, sink chan<- *CampaignStatusChanged) (event.Subscription, error) {

	logs, sub, err := _Campaign.contract.WatchLogs(opts, "StatusChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CampaignStatusChanged)
				if err := _Campaign.contract.UnpackLog(event, "StatusChanged", log); err != nil {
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

// ParseStatusChanged is a log parse operation binding the contract event 0xe1377aa21d49fa10bb9ece6a0cd4f75597a90a80c3750f7f7674967f49ab9a62.
//
// Solidity: event StatusChanged(uint8 oldStatus, uint8 newStatus)
func (_Campaign *CampaignFilterer) ParseStatusChanged(log types.Log) (*CampaignStatusChanged, error) {
	event := new(CampaignStatusChanged)
	if err := _Campaign.contract.UnpackLog(event, "StatusChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CampaignWithdrawnIterator is returned from FilterWithdrawn and is used to iterate over the raw logs and unpacked data for Withdrawn events raised by the Campaign contract.
type CampaignWithdrawnIterator struct {
	Event *CampaignWithdrawn // Event containing the contract specifics and raw log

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
func (it *CampaignWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CampaignWithdrawn)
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
		it.Event = new(CampaignWithdrawn)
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
func (it *CampaignWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CampaignWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CampaignWithdrawn represents a Withdrawn event raised by the Campaign contract.
type CampaignWithdrawn struct {
	Creator common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterWithdrawn is a free log retrieval operation binding the contract event 0x7084f5476618d8e60b11ef0d7d3f06914655adb8793e28ff7f018d4c76d505d5.
//
// Solidity: event Withdrawn(address indexed creator, uint256 amount)
func (_Campaign *CampaignFilterer) FilterWithdrawn(opts *bind.FilterOpts, creator []common.Address) (*CampaignWithdrawnIterator, error) {

	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _Campaign.contract.FilterLogs(opts, "Withdrawn", creatorRule)
	if err != nil {
		return nil, err
	}
	return &CampaignWithdrawnIterator{contract: _Campaign.contract, event: "Withdrawn", logs: logs, sub: sub}, nil
}

// WatchWithdrawn is a free log subscription operation binding the contract event 0x7084f5476618d8e60b11ef0d7d3f06914655adb8793e28ff7f018d4c76d505d5.
//
// Solidity: event Withdrawn(address indexed creator, uint256 amount)
func (_Campaign *CampaignFilterer) WatchWithdrawn(opts *bind.WatchOpts, sink chan<- *CampaignWithdrawn, creator []common.Address) (event.Subscription, error) {

	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _Campaign.contract.WatchLogs(opts, "Withdrawn", creatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CampaignWithdrawn)
				if err := _Campaign.contract.UnpackLog(event, "Withdrawn", log); err != nil {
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

// ParseWithdrawn is a log parse operation binding the contract event 0x7084f5476618d8e60b11ef0d7d3f06914655adb8793e28ff7f018d4c76d505d5.
//
// Solidity: event Withdrawn(address indexed creator, uint256 amount)
func (_Campaign *CampaignFilterer) ParseWithdrawn(log types.Log) (*CampaignWithdrawn, error) {
	event := new(CampaignWithdrawn)
	if err := _Campaign.contract.UnpackLog(event, "Withdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
