// (c) 2026, Flare Network. All rights reserved.
// See the file LICENSE for licensing terms.

package cparams

import (
	"fmt"
	"math/big"

	"github.com/ava-labs/libevm/params"

	"github.com/ava-labs/avalanchego/snow"
	"github.com/ava-labs/avalanchego/upgrade"
	"github.com/ava-labs/avalanchego/utils"
	"github.com/ava-labs/avalanchego/utils/constants"
)

// Flare chain IDs. They are distinct from the network IDs in
// utils/constants.
var (
	FlareChainID      = big.NewInt(14)  // https://github.com/ethereum-lists/chains/blob/master/_data/chains/eip155-14.json
	CostonChainID     = big.NewInt(16)  // https://github.com/ethereum-lists/chains/blob/master/_data/chains/eip155-16.json
	SongbirdChainID   = big.NewInt(19)  // https://github.com/ethereum-lists/chains/blob/master/_data/chains/eip155-19.json
	CostwoChainID     = big.NewInt(114) // TO-DO: Register with https://github.com/ethereum-lists
	LocalFlareChainID = big.NewInt(162)
	LocalChainID      = big.NewInt(4294967295)
)

// songbirdTransitionName names the Songbird transition in errors, in the
// style of the [upgrade.Upgrade] names.
const songbirdTransitionName = "SongbirdTransition"

// songbirdTransitionTimestamp returns the Songbird transition time of u, or
// nil when u does not schedule it. The transition is an optional fork that only
// the Songbird-family networks schedule. It must keep being derived exactly as
// the pre-Helicon coreth VM did, because that is the chain config stored on
// every existing Songbird and Coston database: the compatibility check on
// startup refuses a schedule that lacks a fork the stored one has activated.
func songbirdTransitionTimestamp(u upgrade.Config) *uint64 {
	if u.SongbirdTransitionTime.IsZero() {
		return nil
	}
	return new(upgrade.UnixTimestamp(u.SongbirdTransitionTime))
}

// IsSongbirdTransition returns whether time represents a block with a
// timestamp after the Songbird transition (to the common Flare codebase) time.
func (c *ChainConfig) IsSongbirdTransition(time uint64) bool {
	return fork{c.SongbirdTransitionTimestamp}.isActive(time)
}

// checkSongbirdTransitionCompatible is the Songbird transition's part of
// [ChainConfig.CheckConfigCompatible]: a transition that is active at the
// head may be neither rescheduled nor dropped. Upstream's loop only covers
// the [upgrade.Upgrade] forks.
func (c *ChainConfig) checkSongbirdTransitionCompatible(newCfg *ChainConfig, headTime uint64) *params.ConfigCompatError {
	var (
		oldFork = fork{c.SongbirdTransitionTimestamp}
		newFork = fork{newCfg.SongbirdTransitionTimestamp}
	)
	if utils.PtrEqual(oldFork.time, newFork.time) {
		return nil
	}
	// Either fork could retroactively deactivate the transition.
	if oldFork.isActive(headTime) || newFork.isActive(headTime) {
		return params.NewTimestampCompatError(
			songbirdTransitionName+" fork block timestamp",
			oldFork.time,
			newFork.time,
		)
	}
	return nil
}

// checkSongbirdTransitionForkOrder is the Songbird transition's part of
// [ChainConfig.CheckConfigForkOrder]. The transition is optional: it may stay
// unscheduled while later forks are scheduled (upstream's loop then compares
// its neighbours with each other), but once scheduled it must lie between
// Apricot Phase 5 and Apricot Phase Pre-6.
func (c *ChainConfig) checkSongbirdTransitionForkOrder() error {
	cur := c.SongbirdTransitionTimestamp
	if cur == nil {
		return nil
	}
	prev := c.ApricotPhase5Timestamp
	if prev == nil {
		return fmt.Errorf("unsupported fork ordering: %s not enabled, but %s enabled at timestamp %d",
			upgrade.ApricotPhase5, songbirdTransitionName, *cur)
	}
	if *prev > *cur {
		return fmt.Errorf("unsupported fork ordering: %s enabled at timestamp %d, but %s enabled at timestamp %d",
			upgrade.ApricotPhase5, *prev, songbirdTransitionName, *cur)
	}
	if next := c.ApricotPhasePre6Timestamp; next != nil && *cur > *next {
		return fmt.Errorf("unsupported fork ordering: %s enabled at timestamp %d, but %s enabled at timestamp %d",
			songbirdTransitionName, *cur, upgrade.ApricotPhasePre6, *next)
	}
	return nil
}

// requireSnowCtx returns the Avalanche context, panicking if it is nil.
//
// Network classification (Songbird / Flare-family) is consensus-relevant: it
// selects the ACP-283 minimum gas price floor and the Flare/Songbird
// transaction-application rules. SnowCtx is populated during VM initialization
// (see parseGenesis) and is intentionally not serialized (json:"-"). A nil
// value here therefore means the config never went through initialization or
// lost its context (e.g. a JSON/DB round-trip). Rather than silently falling
// back to Avalanche semantics — which would mis-activate consensus rules on a
// Flare/Songbird network — we fail loud.
func (c *ChainConfig) requireSnowCtx(caller string) *snow.Context {
	if c.SnowCtx == nil {
		panic("cparams.ChainConfig." + caller + ": SnowCtx is nil; network classification requires the SnowCtx set during VM initialization")
	}
	return c.SnowCtx
}

// IsSongbirdCode returns true if this is a Songbird-related network (Songbird,
// Coston, or Local). This is determined by the network ID from the Avalanche
// context.
func (c *ChainConfig) IsSongbirdCode() bool {
	if c == nil {
		return false
	}
	networkID := c.requireSnowCtx("IsSongbirdCode").NetworkID
	return networkID == constants.SongbirdID || networkID == constants.CostonID || networkID == constants.LocalID
}

// IsFlareFamilyCode returns true if this is any Flare- or Songbird-family
// network (Flare, Costwo, LocalFlare, Songbird, Coston, Local).
func (c *ChainConfig) IsFlareFamilyCode() bool {
	if c == nil {
		return false
	}
	id := c.requireSnowCtx("IsFlareFamilyCode").NetworkID
	return constants.IsFlareNetworkID(id) || constants.IsSgbNetworkID(id)
}
