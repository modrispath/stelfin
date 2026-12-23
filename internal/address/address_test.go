package address

import (
	"strings"
	"testing"

	"github.com/stellar/go-stellar-sdk/keypair"
	"github.com/stellar/go-stellar-sdk/strkey"
)

// muxedOf folds id into account the way an exchange's deposit address does.
func muxedOf(t *testing.T, account string, id uint64) string {
	t.Helper()
	muxed := &strkey.MuxedAccount{}
	if err := muxed.SetAccountID(account); err != nil {
		t.Fatalf("SetAccountID: %v", err)
	}
	muxed.SetID(id)
	out, err := muxed.Address()
	if err != nil {
		t.Fatalf("Address: %v", err)
	}
	return out
}

// TestMuxedRoundTrip: an M… is accepted as a destination and resolves back
// to exactly the G… it was made from, id and all — including the largest
// id, which is where a float or a signed read would lose it.
func TestMuxedRoundTrip(t *testing.T) {
	account := keypair.MustRandom().Address()
	for _, id := range []uint64{0, 1, 42, 1<<63 - 1, 1<<64 - 1} {
		muxed := muxedOf(t, account, id)
		if !strings.HasPrefix(muxed, "M") {
			t.Errorf("id %d: %q does not start with M", id, muxed)
		}
		if !IsDestination(muxed) || !IsMuxed(muxed) {
			t.Errorf("id %d: %q is not accepted as a muxed destination", id, muxed)
		}
		if got := Account(muxed); got != account {
			t.Errorf("id %d: Account(%q) = %q, want %q", id, muxed, got, account)
		}
		if got, ok := MuxedAccount(muxed); !ok || got != account {
			t.Errorf("id %d: MuxedAccount(%q) = %q, %v", id, muxed, got, ok)
		}
		decoded, err := strkey.DecodeMuxedAccount(muxed)
		if err != nil || decoded.ID() != id {
			t.Errorf("id %d: decoded id %v, err %v", id, decoded, err)
		}
	}

	if !IsDestination(account) || IsMuxed(account) {
		t.Errorf("a plain G… %q is not a plain destination", account)
	}
	if got := Account(account); got != account {
		t.Errorf("Account(%q) = %q, want itself", account, got)
	}
	if _, ok := MuxedAccount(account); ok {
		t.Errorf("MuxedAccount(%q) claims a G… is muxed", account)
	}
}

// TestWhatIsNotADestination: a contract address, a checksum that does not
// hold, and plain text are all refused, and Account leaves them unchanged
// so no comparison against a real account can match them.
func TestWhatIsNotADestination(t *testing.T) {
	account := keypair.MustRandom().Address()
	broken := muxedOf(t, account, 7)
	last := byte('A')
	if broken[len(broken)-1] == last {
		last = 'B'
	}
	broken = broken[:len(broken)-1] + string(last)

	for _, s := range []string{
		"",
		"mum",
		"CAAQCAIBAEAQCAIBAEAQCAIBAEAQCAIBAEAQCAIBAEAQCAIBAEAQC526",
		broken,
		account[:len(account)-1],
	} {
		if IsDestination(s) {
			t.Errorf("IsDestination(%q) = true", s)
		}
		if got := Account(s); got != s {
			t.Errorf("Account(%q) = %q, want it unchanged", s, got)
		}
	}
}
