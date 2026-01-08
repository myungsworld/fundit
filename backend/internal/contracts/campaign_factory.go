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

// CampaignFactoryMetaData contains all meta data concerning the CampaignFactory contract.
var CampaignFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"campaignAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"title\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"goal\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"CampaignCreated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"campaigns\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"campaignsByCreator\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_title\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_description\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_goal\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_durationDays\",\"type\":\"uint256\"}],\"name\":\"createCampaign\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAllCampaigns\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCampaignCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_creator\",\"type\":\"address\"}],\"name\":\"getCampaignsByCreator\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_offset\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_limit\",\"type\":\"uint256\"}],\"name\":\"getCampaignsPaginated\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"platformFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_fee\",\"type\":\"uint256\"}],\"name\":\"setPlatformFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x6080604052348015600e575f5ffd5b50600280546001600160a01b031916331790555f600355611a9c806100325f395ff3fe608060405234801561000f575f5ffd5b50600436106100a6575f3560e01c80638da5cb5b1161006e5780638da5cb5b14610122578063a318f26914610135578063bff7848114610148578063d5b8d84a1461015b578063f2fde38b1461016e578063f597c73b14610181575f5ffd5b806312e8e2c3146100aa578063141961bc146100bf57806326232a2e146100ef5780636caa92181461010657806386cdf6041461010d575b5f5ffd5b6100bd6100b8366004610628565b610194565b005b6100d26100cd366004610628565b610226565b6040516001600160a01b0390911681526020015b60405180910390f35b6100f860035481565b6040519081526020016100e6565b5f546100f8565b61011561024d565b6040516100e6919061063f565b6002546100d2906001600160a01b031681565b6100d2610143366004610729565b6102ac565b6100d26101563660046107b8565b6103b8565b6101156101693660046107e0565b6103ec565b6100bd61017c3660046107e0565b61045f565b61011561018f366004610800565b610510565b6002546001600160a01b031633146101e05760405162461bcd60e51b815260206004820152600a60248201526927b7363c9037bbb732b960b11b60448201526064015b60405180910390fd5b6103e88111156102215760405162461bcd60e51b815260206004820152600c60248201526b08ccaca40e8dede40d0d2ced60a31b60448201526064016101d7565b600355565b5f8181548110610234575f80fd5b5f918252602090912001546001600160a01b0316905081565b60605f8054806020026020016040519081016040528092919081815260200182805480156102a257602002820191905f5260205f20905b81546001600160a01b03168152600190910190602001808311610284575b5050505050905090565b5f5f33868686866040516102bf9061061b565b6102cd95949392919061084e565b604051809103905ff0801580156102e6573d5f5f3e3d5ffd5b505f8054600181810183557f290decd9548b62a8d60345a988386fc84ba6bc95484008f6362f93160ef3e56390910180546001600160a01b0385166001600160a01b03199182168117909255338085526020848152604086208054958601815586529094209092018054909216811790915591925082917f810c1f0481c76c27bfb99d47b443b405e6f4d247fb07302759cb36d58742d07f898861038d89620151806108ac565b61039790426108c3565b6040516103a6939291906108d6565b60405180910390a39695505050505050565b6001602052815f5260405f2081815481106103d1575f80fd5b5f918252602090912001546001600160a01b03169150829050565b6001600160a01b0381165f9081526001602090815260409182902080548351818402810184019094528084526060939283018282801561045357602002820191905f5260205f20905b81546001600160a01b03168152600190910190602001808311610435575b50505050509050919050565b6002546001600160a01b031633146104a65760405162461bcd60e51b815260206004820152600a60248201526927b7363c9037bbb732b960b11b60448201526064016101d7565b6001600160a01b0381166104ee5760405162461bcd60e51b815260206004820152600f60248201526e496e76616c6964206164647265737360881b60448201526064016101d7565b600280546001600160a01b0319166001600160a01b0392909216919091179055565b5f54606090808410610531575050604080515f815260208101909152610615565b5f61053c84866108c3565b9050818111156105495750805b5f61055486836108fa565b90505f8167ffffffffffffffff8111156105705761057061068a565b604051908082528060200260200182016040528015610599578160200160208202803683370190505b5090505f5b8281101561060e575f6105b1828a6108c3565b815481106105c1576105c161090d565b905f5260205f20015f9054906101000a90046001600160a01b03168282815181106105ee576105ee61090d565b6001600160a01b039092166020928302919091019091015260010161059e565b5093505050505b92915050565b6111458061092283390190565b5f60208284031215610638575f5ffd5b5035919050565b602080825282518282018190525f918401906040840190835b8181101561067f5783516001600160a01b0316835260209384019390920191600101610658565b509095945050505050565b634e487b7160e01b5f52604160045260245ffd5b5f82601f8301126106ad575f5ffd5b813567ffffffffffffffff8111156106c7576106c761068a565b604051601f8201601f19908116603f0116810167ffffffffffffffff811182821017156106f6576106f661068a565b60405281815283820160200185101561070d575f5ffd5b816020850160208301375f918101602001919091529392505050565b5f5f5f5f6080858703121561073c575f5ffd5b843567ffffffffffffffff811115610752575f5ffd5b61075e8782880161069e565b945050602085013567ffffffffffffffff81111561077a575f5ffd5b6107868782880161069e565b949794965050505060408301359260600135919050565b80356001600160a01b03811681146107b3575f5ffd5b919050565b5f5f604083850312156107c9575f5ffd5b6107d28361079d565b946020939093013593505050565b5f602082840312156107f0575f5ffd5b6107f98261079d565b9392505050565b5f5f60408385031215610811575f5ffd5b50508035926020909101359150565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b6001600160a01b038616815260a0602082018190525f9061087190830187610820565b82810360408401526108838187610820565b60608401959095525050608001529392505050565b634e487b7160e01b5f52601160045260245ffd5b808202811582820484141761061557610615610898565b8082018082111561061557610615610898565b606081525f6108e86060830186610820565b60208301949094525060400152919050565b8181038181111561061557610615610898565b634e487b7160e01b5f52603260045260245ffdfe608060405234801561000f575f5ffd5b5060405161114538038061114583398101604081905261002e9161022c565b6001600160a01b0385166100895760405162461bcd60e51b815260206004820152601760248201527f496e76616c69642063726561746f72206164647265737300000000000000000060448201526064015b60405180910390fd5b5f82116100d85760405162461bcd60e51b815260206004820152601b60248201527f476f616c206d7573742062652067726561746572207468616e203000000000006044820152606401610080565b5f81116101275760405162461bcd60e51b815260206004820152601f60248201527f4475726174696f6e206d7573742062652067726561746572207468616e2030006044820152606401610080565b5f80546001600160a01b0319166001600160a01b038716179055600161014d858261034f565b50600261015a848261034f565b50600382905561016d8162015180610421565b610177904261043e565b60045550506006805460ff1916905550610451915050565b634e487b7160e01b5f52604160045260245ffd5b5f82601f8301126101b2575f5ffd5b81516001600160401b038111156101cb576101cb61018f565b604051601f8201601f19908116603f011681016001600160401b03811182821017156101f9576101f961018f565b604052818152838201602001851015610210575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f5f5f5f60a08688031215610240575f5ffd5b85516001600160a01b0381168114610256575f5ffd5b60208701519095506001600160401b03811115610271575f5ffd5b61027d888289016101a3565b604088015190955090506001600160401b0381111561029a575f5ffd5b6102a6888289016101a3565b606088015160809098015196999598509695949350505050565b600181811c908216806102d457607f821691505b6020821081036102f257634e487b7160e01b5f52602260045260245ffd5b50919050565b601f82111561034a578282111561034a57805f5260205f20601f840160051c602085101561032357505f5b90810190601f840160051c035f5b81811015610346575f83820155600101610331565b5050505b505050565b81516001600160401b038111156103685761036861018f565b61037c8161037684546102c0565b846102f8565b6020601f8211600181146103ae575f83156103975750848201515b5f19600385901b1c1916600184901b178455610406565b5f84815260208120601f198516915b828110156103dd57878501518255602094850194600190920191016103bd565b50848210156103fa57868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b634e487b7160e01b5f52601160045260245ffd5b80820281158282048414176104385761043861040d565b92915050565b808201808211156104385761043861040d565b610ce78061045e5f395ff3fe6080604052600436106100ef575f3560e01c80634051ddac116100875780637284e416116100575780637284e41614610270578063ad044f4914610284578063b60d428814610299578063c7e98f26146102a1575f5ffd5b80634051ddac146101e957806342e94c90146102105780634a79d50c1461023b578063590e1ae31461025c575f5ffd5b806329dcb0cf116100c257806329dcb0cf1461018a5780633cb5d1001461019f5780633ccfd60b146101be57806340193883146101d4575f5ffd5b806302d05d3f146100f35780631300a6d11461012e578063200d2ed214610150578063253da8bd14610176575b5f5ffd5b3480156100fe575f5ffd5b505f54610111906001600160a01b031681565b6040516001600160a01b0390911681526020015b60405180910390f35b348015610139575f5ffd5b506101426102b5565b604051908152602001610125565b34801561015b575f5ffd5b506006546101699060ff1681565b6040516101259190610b00565b348015610181575f5ffd5b50600854610142565b348015610195575f5ffd5b5061014260045481565b3480156101aa575f5ffd5b506101116101b9366004610b14565b6102d7565b3480156101c9575f5ffd5b506101d26102ff565b005b3480156101df575f5ffd5b5061014260035481565b3480156101f4575f5ffd5b506101fd610511565b6040516101259796959493929190610b59565b34801561021b575f5ffd5b5061014261022a366004610baf565b60076020525f908152604090205481565b348015610246575f5ffd5b5061024f6105ee565b6040516101259190610bdc565b348015610267575f5ffd5b506101d261067a565b34801561027b575f5ffd5b5061024f610860565b34801561028f575f5ffd5b5061014260055481565b6101d261086d565b3480156102ac575f5ffd5b50610142610a3d565b5f60045442106102c457505f90565b426004546102d29190610c02565b905090565b600881815481106102e6575f80fd5b5f918252602090912001546001600160a01b0316905081565b5f546001600160a01b0316331461035d5760405162461bcd60e51b815260206004820152601960248201527f4f6e6c792063726561746f722063616e2077697468647261770000000000000060448201526064015b60405180910390fd5b600160065460ff16600381111561037657610376610acc565b148061039357506004544210158015610393575060035460055410155b6103d25760405162461bcd60e51b815260206004820152601060248201526f11dbd85b081b9bdd081c995858da195960821b6044820152606401610354565b600360065460ff1660038111156103eb576103eb610acc565b0361042c5760405162461bcd60e51b815260206004820152601160248201527020b63932b0b23c903bb4ba34323930bbb760791b6044820152606401610354565b6005546104396003610a67565b5f80546040516001600160a01b039091169083908381818185875af1925050503d805f8114610483576040519150601f19603f3d011682016040523d82523d5f602084013e610488565b606091505b50509050806104cb5760405162461bcd60e51b815260206004820152600f60248201526e151c985b9cd9995c8819985a5b1959608a1b6044820152606401610354565b5f546040518381526001600160a01b03909116907f7084f5476618d8e60b11ef0d7d3f06914655adb8793e28ff7f018d4c76d505d5906020015b60405180910390a25050565b5f60605f5f5f5f5f5f5f9054906101000a90046001600160a01b0316600160035460045460055460088054905060065f9054906101000a900460ff1685805461055990610c15565b80601f016020809104026020016040519081016040528092919081815260200182805461058590610c15565b80156105d05780601f106105a7576101008083540402835291602001916105d0565b820191905f5260205f20905b8154815290600101906020018083116105b357829003601f168201915b50505050509550965096509650965096509650965090919293949596565b600180546105fb90610c15565b80601f016020809104026020016040519081016040528092919081815260200182805461062790610c15565b80156106725780601f1061064957610100808354040283529160200191610672565b820191905f5260205f20905b81548152906001019060200180831161065557829003601f168201915b505050505081565b6004544210156106c15760405162461bcd60e51b815260206004820152601260248201527110d85b5c185a59db881b9bdd08195b99195960721b6044820152606401610354565b600354600554106107145760405162461bcd60e51b815260206004820152601b60248201527f476f616c2077617320726561636865642c206e6f20726566756e6400000000006044820152606401610354565b335f9081526007602052604090205461076f5760405162461bcd60e51b815260206004820152601960248201527f4e6f20636f6e747269627574696f6e20746f20726566756e64000000000000006044820152606401610354565b5f60065460ff16600381111561078757610787610acc565b03610796576107966002610a67565b335f81815260076020526040808220805490839055905190929083908381818185875af1925050503d805f81146107e8576040519150601f19603f3d011682016040523d82523d5f602084013e6107ed565b606091505b505090508061082e5760405162461bcd60e51b815260206004820152600d60248201526c1499599d5b990819985a5b1959609a1b6044820152606401610354565b60405182815233907fd7dee2702d63ad89917b6a4da9981c90c4d24f8c2bdfd64c604ecae57d8d065190602001610505565b600280546105fb90610c15565b5f60065460ff16600381111561088557610885610acc565b146108cb5760405162461bcd60e51b815260206004820152601660248201527543616d706169676e206973206e6f742061637469766560501b6044820152606401610354565b60045442106109115760405162461bcd60e51b815260206004820152601260248201527110d85b5c185a59db881a185cc8195b99195960721b6044820152606401610354565b5f34116109505760405162461bcd60e51b815260206004820152600d60248201526c09aeae6e840e6cadcc8408aa89609b1b6044820152606401610354565b335f9081526007602052604081205490036109a757600880546001810182555f919091527ff3f7a9fe364faab93b216da50a3214154f22a0a2b415b23a84c8169e8b636ee30180546001600160a01b031916331790555b335f90815260076020526040812080543492906109c5908490610c4d565b925050819055503460055f8282546109dd9190610c4d565b909155505060055460405133917fcd909ec339185c4598a4096e174308fbdf136d117f230960f873a2f2e81f63af91610a1e91348252602082015260400190565b60405180910390a260035460055410610a3b57610a3b6001610a67565b565b5f6003545f03610a4c57505f90565b600354600554610a5d906064610c60565b6102d29190610c77565b6006805460ff811691839160ff19166001836003811115610a8a57610a8a610acc565b02179055507fe1377aa21d49fa10bb9ece6a0cd4f75597a90a80c3750f7f7674967f49ab9a628183604051610ac0929190610c96565b60405180910390a15050565b634e487b7160e01b5f52602160045260245ffd5b60048110610afc57634e487b7160e01b5f52602160045260245ffd5b9052565b60208101610b0e8284610ae0565b92915050565b5f60208284031215610b24575f5ffd5b5035919050565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b6001600160a01b038816815260e0602082018190525f90610b7c90830189610b2b565b90508660408301528560608301528460808301528360a0830152610ba360c0830184610ae0565b98975050505050505050565b5f60208284031215610bbf575f5ffd5b81356001600160a01b0381168114610bd5575f5ffd5b9392505050565b602081525f610bd56020830184610b2b565b634e487b7160e01b5f52601160045260245ffd5b81810381811115610b0e57610b0e610bee565b600181811c90821680610c2957607f821691505b602082108103610c4757634e487b7160e01b5f52602260045260245ffd5b50919050565b80820180821115610b0e57610b0e610bee565b8082028115828204841417610b0e57610b0e610bee565b5f82610c9157634e487b7160e01b5f52601260045260245ffd5b500490565b60408101610ca48285610ae0565b610bd56020830184610ae056fea264697066735822122072ad835b75ce061089b6a119bec5270e70f8f8a19e573cdacbf544a9e6fdd88564736f6c63430008210033a26469706673582212207cb9ed31631ca63fe6cd8cc5c8f172f5318a5bd713476a03368c41eff6d8911264736f6c63430008210033",
}

// CampaignFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use CampaignFactoryMetaData.ABI instead.
var CampaignFactoryABI = CampaignFactoryMetaData.ABI

// CampaignFactoryBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use CampaignFactoryMetaData.Bin instead.
var CampaignFactoryBin = CampaignFactoryMetaData.Bin

// DeployCampaignFactory deploys a new Ethereum contract, binding an instance of CampaignFactory to it.
func DeployCampaignFactory(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *CampaignFactory, error) {
	parsed, err := CampaignFactoryMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(CampaignFactoryBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &CampaignFactory{CampaignFactoryCaller: CampaignFactoryCaller{contract: contract}, CampaignFactoryTransactor: CampaignFactoryTransactor{contract: contract}, CampaignFactoryFilterer: CampaignFactoryFilterer{contract: contract}}, nil
}

// CampaignFactory is an auto generated Go binding around an Ethereum contract.
type CampaignFactory struct {
	CampaignFactoryCaller     // Read-only binding to the contract
	CampaignFactoryTransactor // Write-only binding to the contract
	CampaignFactoryFilterer   // Log filterer for contract events
}

// CampaignFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type CampaignFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CampaignFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CampaignFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CampaignFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CampaignFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CampaignFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CampaignFactorySession struct {
	Contract     *CampaignFactory  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// CampaignFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CampaignFactoryCallerSession struct {
	Contract *CampaignFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// CampaignFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CampaignFactoryTransactorSession struct {
	Contract     *CampaignFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// CampaignFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type CampaignFactoryRaw struct {
	Contract *CampaignFactory // Generic contract binding to access the raw methods on
}

// CampaignFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CampaignFactoryCallerRaw struct {
	Contract *CampaignFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// CampaignFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CampaignFactoryTransactorRaw struct {
	Contract *CampaignFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCampaignFactory creates a new instance of CampaignFactory, bound to a specific deployed contract.
func NewCampaignFactory(address common.Address, backend bind.ContractBackend) (*CampaignFactory, error) {
	contract, err := bindCampaignFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &CampaignFactory{CampaignFactoryCaller: CampaignFactoryCaller{contract: contract}, CampaignFactoryTransactor: CampaignFactoryTransactor{contract: contract}, CampaignFactoryFilterer: CampaignFactoryFilterer{contract: contract}}, nil
}

// NewCampaignFactoryCaller creates a new read-only instance of CampaignFactory, bound to a specific deployed contract.
func NewCampaignFactoryCaller(address common.Address, caller bind.ContractCaller) (*CampaignFactoryCaller, error) {
	contract, err := bindCampaignFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CampaignFactoryCaller{contract: contract}, nil
}

// NewCampaignFactoryTransactor creates a new write-only instance of CampaignFactory, bound to a specific deployed contract.
func NewCampaignFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*CampaignFactoryTransactor, error) {
	contract, err := bindCampaignFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CampaignFactoryTransactor{contract: contract}, nil
}

// NewCampaignFactoryFilterer creates a new log filterer instance of CampaignFactory, bound to a specific deployed contract.
func NewCampaignFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*CampaignFactoryFilterer, error) {
	contract, err := bindCampaignFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CampaignFactoryFilterer{contract: contract}, nil
}

// bindCampaignFactory binds a generic wrapper to an already deployed contract.
func bindCampaignFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CampaignFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CampaignFactory *CampaignFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CampaignFactory.Contract.CampaignFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CampaignFactory *CampaignFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CampaignFactory.Contract.CampaignFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CampaignFactory *CampaignFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CampaignFactory.Contract.CampaignFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CampaignFactory *CampaignFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CampaignFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CampaignFactory *CampaignFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CampaignFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CampaignFactory *CampaignFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CampaignFactory.Contract.contract.Transact(opts, method, params...)
}

// Campaigns is a free data retrieval call binding the contract method 0x141961bc.
//
// Solidity: function campaigns(uint256 ) view returns(address)
func (_CampaignFactory *CampaignFactoryCaller) Campaigns(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _CampaignFactory.contract.Call(opts, &out, "campaigns", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Campaigns is a free data retrieval call binding the contract method 0x141961bc.
//
// Solidity: function campaigns(uint256 ) view returns(address)
func (_CampaignFactory *CampaignFactorySession) Campaigns(arg0 *big.Int) (common.Address, error) {
	return _CampaignFactory.Contract.Campaigns(&_CampaignFactory.CallOpts, arg0)
}

// Campaigns is a free data retrieval call binding the contract method 0x141961bc.
//
// Solidity: function campaigns(uint256 ) view returns(address)
func (_CampaignFactory *CampaignFactoryCallerSession) Campaigns(arg0 *big.Int) (common.Address, error) {
	return _CampaignFactory.Contract.Campaigns(&_CampaignFactory.CallOpts, arg0)
}

// CampaignsByCreator is a free data retrieval call binding the contract method 0xbff78481.
//
// Solidity: function campaignsByCreator(address , uint256 ) view returns(address)
func (_CampaignFactory *CampaignFactoryCaller) CampaignsByCreator(opts *bind.CallOpts, arg0 common.Address, arg1 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _CampaignFactory.contract.Call(opts, &out, "campaignsByCreator", arg0, arg1)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// CampaignsByCreator is a free data retrieval call binding the contract method 0xbff78481.
//
// Solidity: function campaignsByCreator(address , uint256 ) view returns(address)
func (_CampaignFactory *CampaignFactorySession) CampaignsByCreator(arg0 common.Address, arg1 *big.Int) (common.Address, error) {
	return _CampaignFactory.Contract.CampaignsByCreator(&_CampaignFactory.CallOpts, arg0, arg1)
}

// CampaignsByCreator is a free data retrieval call binding the contract method 0xbff78481.
//
// Solidity: function campaignsByCreator(address , uint256 ) view returns(address)
func (_CampaignFactory *CampaignFactoryCallerSession) CampaignsByCreator(arg0 common.Address, arg1 *big.Int) (common.Address, error) {
	return _CampaignFactory.Contract.CampaignsByCreator(&_CampaignFactory.CallOpts, arg0, arg1)
}

// GetAllCampaigns is a free data retrieval call binding the contract method 0x86cdf604.
//
// Solidity: function getAllCampaigns() view returns(address[])
func (_CampaignFactory *CampaignFactoryCaller) GetAllCampaigns(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _CampaignFactory.contract.Call(opts, &out, "getAllCampaigns")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetAllCampaigns is a free data retrieval call binding the contract method 0x86cdf604.
//
// Solidity: function getAllCampaigns() view returns(address[])
func (_CampaignFactory *CampaignFactorySession) GetAllCampaigns() ([]common.Address, error) {
	return _CampaignFactory.Contract.GetAllCampaigns(&_CampaignFactory.CallOpts)
}

// GetAllCampaigns is a free data retrieval call binding the contract method 0x86cdf604.
//
// Solidity: function getAllCampaigns() view returns(address[])
func (_CampaignFactory *CampaignFactoryCallerSession) GetAllCampaigns() ([]common.Address, error) {
	return _CampaignFactory.Contract.GetAllCampaigns(&_CampaignFactory.CallOpts)
}

// GetCampaignCount is a free data retrieval call binding the contract method 0x6caa9218.
//
// Solidity: function getCampaignCount() view returns(uint256)
func (_CampaignFactory *CampaignFactoryCaller) GetCampaignCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CampaignFactory.contract.Call(opts, &out, "getCampaignCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetCampaignCount is a free data retrieval call binding the contract method 0x6caa9218.
//
// Solidity: function getCampaignCount() view returns(uint256)
func (_CampaignFactory *CampaignFactorySession) GetCampaignCount() (*big.Int, error) {
	return _CampaignFactory.Contract.GetCampaignCount(&_CampaignFactory.CallOpts)
}

// GetCampaignCount is a free data retrieval call binding the contract method 0x6caa9218.
//
// Solidity: function getCampaignCount() view returns(uint256)
func (_CampaignFactory *CampaignFactoryCallerSession) GetCampaignCount() (*big.Int, error) {
	return _CampaignFactory.Contract.GetCampaignCount(&_CampaignFactory.CallOpts)
}

// GetCampaignsByCreator is a free data retrieval call binding the contract method 0xd5b8d84a.
//
// Solidity: function getCampaignsByCreator(address _creator) view returns(address[])
func (_CampaignFactory *CampaignFactoryCaller) GetCampaignsByCreator(opts *bind.CallOpts, _creator common.Address) ([]common.Address, error) {
	var out []interface{}
	err := _CampaignFactory.contract.Call(opts, &out, "getCampaignsByCreator", _creator)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetCampaignsByCreator is a free data retrieval call binding the contract method 0xd5b8d84a.
//
// Solidity: function getCampaignsByCreator(address _creator) view returns(address[])
func (_CampaignFactory *CampaignFactorySession) GetCampaignsByCreator(_creator common.Address) ([]common.Address, error) {
	return _CampaignFactory.Contract.GetCampaignsByCreator(&_CampaignFactory.CallOpts, _creator)
}

// GetCampaignsByCreator is a free data retrieval call binding the contract method 0xd5b8d84a.
//
// Solidity: function getCampaignsByCreator(address _creator) view returns(address[])
func (_CampaignFactory *CampaignFactoryCallerSession) GetCampaignsByCreator(_creator common.Address) ([]common.Address, error) {
	return _CampaignFactory.Contract.GetCampaignsByCreator(&_CampaignFactory.CallOpts, _creator)
}

// GetCampaignsPaginated is a free data retrieval call binding the contract method 0xf597c73b.
//
// Solidity: function getCampaignsPaginated(uint256 _offset, uint256 _limit) view returns(address[])
func (_CampaignFactory *CampaignFactoryCaller) GetCampaignsPaginated(opts *bind.CallOpts, _offset *big.Int, _limit *big.Int) ([]common.Address, error) {
	var out []interface{}
	err := _CampaignFactory.contract.Call(opts, &out, "getCampaignsPaginated", _offset, _limit)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetCampaignsPaginated is a free data retrieval call binding the contract method 0xf597c73b.
//
// Solidity: function getCampaignsPaginated(uint256 _offset, uint256 _limit) view returns(address[])
func (_CampaignFactory *CampaignFactorySession) GetCampaignsPaginated(_offset *big.Int, _limit *big.Int) ([]common.Address, error) {
	return _CampaignFactory.Contract.GetCampaignsPaginated(&_CampaignFactory.CallOpts, _offset, _limit)
}

// GetCampaignsPaginated is a free data retrieval call binding the contract method 0xf597c73b.
//
// Solidity: function getCampaignsPaginated(uint256 _offset, uint256 _limit) view returns(address[])
func (_CampaignFactory *CampaignFactoryCallerSession) GetCampaignsPaginated(_offset *big.Int, _limit *big.Int) ([]common.Address, error) {
	return _CampaignFactory.Contract.GetCampaignsPaginated(&_CampaignFactory.CallOpts, _offset, _limit)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CampaignFactory *CampaignFactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CampaignFactory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CampaignFactory *CampaignFactorySession) Owner() (common.Address, error) {
	return _CampaignFactory.Contract.Owner(&_CampaignFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CampaignFactory *CampaignFactoryCallerSession) Owner() (common.Address, error) {
	return _CampaignFactory.Contract.Owner(&_CampaignFactory.CallOpts)
}

// PlatformFee is a free data retrieval call binding the contract method 0x26232a2e.
//
// Solidity: function platformFee() view returns(uint256)
func (_CampaignFactory *CampaignFactoryCaller) PlatformFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CampaignFactory.contract.Call(opts, &out, "platformFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PlatformFee is a free data retrieval call binding the contract method 0x26232a2e.
//
// Solidity: function platformFee() view returns(uint256)
func (_CampaignFactory *CampaignFactorySession) PlatformFee() (*big.Int, error) {
	return _CampaignFactory.Contract.PlatformFee(&_CampaignFactory.CallOpts)
}

// PlatformFee is a free data retrieval call binding the contract method 0x26232a2e.
//
// Solidity: function platformFee() view returns(uint256)
func (_CampaignFactory *CampaignFactoryCallerSession) PlatformFee() (*big.Int, error) {
	return _CampaignFactory.Contract.PlatformFee(&_CampaignFactory.CallOpts)
}

// CreateCampaign is a paid mutator transaction binding the contract method 0xa318f269.
//
// Solidity: function createCampaign(string _title, string _description, uint256 _goal, uint256 _durationDays) returns(address)
func (_CampaignFactory *CampaignFactoryTransactor) CreateCampaign(opts *bind.TransactOpts, _title string, _description string, _goal *big.Int, _durationDays *big.Int) (*types.Transaction, error) {
	return _CampaignFactory.contract.Transact(opts, "createCampaign", _title, _description, _goal, _durationDays)
}

// CreateCampaign is a paid mutator transaction binding the contract method 0xa318f269.
//
// Solidity: function createCampaign(string _title, string _description, uint256 _goal, uint256 _durationDays) returns(address)
func (_CampaignFactory *CampaignFactorySession) CreateCampaign(_title string, _description string, _goal *big.Int, _durationDays *big.Int) (*types.Transaction, error) {
	return _CampaignFactory.Contract.CreateCampaign(&_CampaignFactory.TransactOpts, _title, _description, _goal, _durationDays)
}

// CreateCampaign is a paid mutator transaction binding the contract method 0xa318f269.
//
// Solidity: function createCampaign(string _title, string _description, uint256 _goal, uint256 _durationDays) returns(address)
func (_CampaignFactory *CampaignFactoryTransactorSession) CreateCampaign(_title string, _description string, _goal *big.Int, _durationDays *big.Int) (*types.Transaction, error) {
	return _CampaignFactory.Contract.CreateCampaign(&_CampaignFactory.TransactOpts, _title, _description, _goal, _durationDays)
}

// SetPlatformFee is a paid mutator transaction binding the contract method 0x12e8e2c3.
//
// Solidity: function setPlatformFee(uint256 _fee) returns()
func (_CampaignFactory *CampaignFactoryTransactor) SetPlatformFee(opts *bind.TransactOpts, _fee *big.Int) (*types.Transaction, error) {
	return _CampaignFactory.contract.Transact(opts, "setPlatformFee", _fee)
}

// SetPlatformFee is a paid mutator transaction binding the contract method 0x12e8e2c3.
//
// Solidity: function setPlatformFee(uint256 _fee) returns()
func (_CampaignFactory *CampaignFactorySession) SetPlatformFee(_fee *big.Int) (*types.Transaction, error) {
	return _CampaignFactory.Contract.SetPlatformFee(&_CampaignFactory.TransactOpts, _fee)
}

// SetPlatformFee is a paid mutator transaction binding the contract method 0x12e8e2c3.
//
// Solidity: function setPlatformFee(uint256 _fee) returns()
func (_CampaignFactory *CampaignFactoryTransactorSession) SetPlatformFee(_fee *big.Int) (*types.Transaction, error) {
	return _CampaignFactory.Contract.SetPlatformFee(&_CampaignFactory.TransactOpts, _fee)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address _newOwner) returns()
func (_CampaignFactory *CampaignFactoryTransactor) TransferOwnership(opts *bind.TransactOpts, _newOwner common.Address) (*types.Transaction, error) {
	return _CampaignFactory.contract.Transact(opts, "transferOwnership", _newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address _newOwner) returns()
func (_CampaignFactory *CampaignFactorySession) TransferOwnership(_newOwner common.Address) (*types.Transaction, error) {
	return _CampaignFactory.Contract.TransferOwnership(&_CampaignFactory.TransactOpts, _newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address _newOwner) returns()
func (_CampaignFactory *CampaignFactoryTransactorSession) TransferOwnership(_newOwner common.Address) (*types.Transaction, error) {
	return _CampaignFactory.Contract.TransferOwnership(&_CampaignFactory.TransactOpts, _newOwner)
}

// CampaignFactoryCampaignCreatedIterator is returned from FilterCampaignCreated and is used to iterate over the raw logs and unpacked data for CampaignCreated events raised by the CampaignFactory contract.
type CampaignFactoryCampaignCreatedIterator struct {
	Event *CampaignFactoryCampaignCreated // Event containing the contract specifics and raw log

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
func (it *CampaignFactoryCampaignCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CampaignFactoryCampaignCreated)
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
		it.Event = new(CampaignFactoryCampaignCreated)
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
func (it *CampaignFactoryCampaignCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CampaignFactoryCampaignCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CampaignFactoryCampaignCreated represents a CampaignCreated event raised by the CampaignFactory contract.
type CampaignFactoryCampaignCreated struct {
	CampaignAddress common.Address
	Creator         common.Address
	Title           string
	Goal            *big.Int
	Deadline        *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterCampaignCreated is a free log retrieval operation binding the contract event 0x810c1f0481c76c27bfb99d47b443b405e6f4d247fb07302759cb36d58742d07f.
//
// Solidity: event CampaignCreated(address indexed campaignAddress, address indexed creator, string title, uint256 goal, uint256 deadline)
func (_CampaignFactory *CampaignFactoryFilterer) FilterCampaignCreated(opts *bind.FilterOpts, campaignAddress []common.Address, creator []common.Address) (*CampaignFactoryCampaignCreatedIterator, error) {

	var campaignAddressRule []interface{}
	for _, campaignAddressItem := range campaignAddress {
		campaignAddressRule = append(campaignAddressRule, campaignAddressItem)
	}
	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _CampaignFactory.contract.FilterLogs(opts, "CampaignCreated", campaignAddressRule, creatorRule)
	if err != nil {
		return nil, err
	}
	return &CampaignFactoryCampaignCreatedIterator{contract: _CampaignFactory.contract, event: "CampaignCreated", logs: logs, sub: sub}, nil
}

// WatchCampaignCreated is a free log subscription operation binding the contract event 0x810c1f0481c76c27bfb99d47b443b405e6f4d247fb07302759cb36d58742d07f.
//
// Solidity: event CampaignCreated(address indexed campaignAddress, address indexed creator, string title, uint256 goal, uint256 deadline)
func (_CampaignFactory *CampaignFactoryFilterer) WatchCampaignCreated(opts *bind.WatchOpts, sink chan<- *CampaignFactoryCampaignCreated, campaignAddress []common.Address, creator []common.Address) (event.Subscription, error) {

	var campaignAddressRule []interface{}
	for _, campaignAddressItem := range campaignAddress {
		campaignAddressRule = append(campaignAddressRule, campaignAddressItem)
	}
	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _CampaignFactory.contract.WatchLogs(opts, "CampaignCreated", campaignAddressRule, creatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CampaignFactoryCampaignCreated)
				if err := _CampaignFactory.contract.UnpackLog(event, "CampaignCreated", log); err != nil {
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

// ParseCampaignCreated is a log parse operation binding the contract event 0x810c1f0481c76c27bfb99d47b443b405e6f4d247fb07302759cb36d58742d07f.
//
// Solidity: event CampaignCreated(address indexed campaignAddress, address indexed creator, string title, uint256 goal, uint256 deadline)
func (_CampaignFactory *CampaignFactoryFilterer) ParseCampaignCreated(log types.Log) (*CampaignFactoryCampaignCreated, error) {
	event := new(CampaignFactoryCampaignCreated)
	if err := _CampaignFactory.contract.UnpackLog(event, "CampaignCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
