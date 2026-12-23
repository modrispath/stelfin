// Package address tells a payment destination from the account under it.
//
// A muxed M… address is a G… account with a 64-bit id folded into the
// address itself, which is how exchanges and custodians hand out deposit
// addresses without a memo. The envelope must carry the M… exactly as given
// — the id is the routing — but everything that is a fact about the account
// (whether it exists, whether it holds a trustline, whether it is on a
// payee list, when it may first be paid) is a fact about the G… under it.
// Keeping the two apart in one place is what stops a caller comparing an
// M… against a list of G… entries and quietly treating a listed payee as a
// stranger.
package address

import "github.com/stellar/go-stellar-sdk/strkey"

// IsDestination reports whether s can receive a classic payment: a G…
// account, or a muxed M… address naming one. A contract C… address cannot,
// and neither can anything whose checksum does not hold.
func IsDestination(s string) bool {
	return strkey.IsValidEd25519PublicKey(s) ||
		strkey.IsValidMuxedAccountEd25519PublicKey(s)
}

// IsMuxed reports whether s is a valid muxed M… address.
func IsMuxed(s string) bool {
	return strkey.IsValidMuxedAccountEd25519PublicKey(s)
}

// Account returns the G… account a destination belongs to: itself for a
// G…, the account under the id for an M…. Anything else comes back
// unchanged, so a comparison against a real account still fails rather
// than matching by accident.
func Account(s string) string {
	if account, ok := MuxedAccount(s); ok {
		return account
	}
	return s
}

// MuxedAccount returns the G… account under a muxed M… address, and
// whether s was one.
func MuxedAccount(s string) (string, bool) {
	muxed, err := strkey.DecodeMuxedAccount(s)
	if err != nil {
		return "", false
	}
	account, err := muxed.AccountID()
	if err != nil {
		return "", false
	}
	return account, true
}
