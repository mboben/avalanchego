// (c) 2026, Flare Network. All rights reserved.
// See the file LICENSE for licensing terms.

package pchaingateway

// Exported for the external pchaingateway_test package, which, like the
// tests of upstream's Warp precompile, exercises the package through its
// public surface.
const (
	ReasonHeightNotCommitted    = reasonHeightNotCommitted
	ReasonHeightAboveBound      = reasonHeightAboveBound
	ReasonInvalidInput          = reasonInvalidInput
	ReasonPageSizeExceedsCap    = reasonPageSizeExceedsCap
	ReasonTxIndexOutOfRange     = reasonTxIndexOutOfRange
	ReasonUnsupportedTx         = reasonUnsupportedTx
	ReasonInputIndexOutOfRange  = reasonInputIndexOutOfRange
	ReasonOutputIndexOutOfRange = reasonOutputIndexOutOfRange
)

var (
	ErrPChainReaderUnavailable = errPChainReaderUnavailable
	ErrChainContextUnavailable = errChainContextUnavailable

	RevertReason         = revertReason
	ToTx                 = toTx
	ToInput              = toInput
	ToOutput             = toOutput
	StakeOwnerCandidates = stakeOwnerCandidates
	SignatureOf          = signatureOf
	CChainOwner          = cChainOwner
	SmallestBech32       = smallestBech32
)
