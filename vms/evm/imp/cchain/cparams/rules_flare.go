// (c) 2026, Flare Network. All rights reserved.
// See the file LICENSE for licensing terms.

package cparams

import (
	"maps"

	"github.com/ava-labs/libevm/common"
	"github.com/ava-labs/libevm/core/vm"

	"github.com/ava-labs/avalanchego/graft/coreth/precompile/contracts/pchaingateway"
)

// precompiledContractsHelicon is the precompile set from Helicon on:
// upstream's Granite set plus the Flare P-chain gateway, which
// [Rules.currentPrecompiles] selects at Helicon.
//
// Like Warp, the gateway is dispatched by [Rules.PrecompileOverride] only: it
// is not one of the [Rules.ActivePrecompiles], so its address is not warm at
// the start of a transaction (EIP-2929) and the first call to it pays the cold
// account access. Adding it there would change the gas of every such call.
var precompiledContractsHelicon = func() map[common.Address]vm.PrecompiledContract {
	precompiles := maps.Clone(precompiledContractsGranite)
	precompiles[pchaingateway.ContractAddress] = makePrecompile(pchaingateway.PChainGatewayPrecompile)
	return precompiles
}()
