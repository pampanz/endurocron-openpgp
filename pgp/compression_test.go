package pgp

import (
	"strings"
	"testing"
)

// GopenPGP compresses only when both the phone's key and the recipient's key list ZIP. The fixture server key is
// made by Bouncy Castle's Pgp.generate, which lists it since December 23, 2026; older server keys don't, and then
// messages go uncompressed (still valid, a little larger).
func TestSealsCompressedForABouncyCastleServerKey(t *testing.T) {
	phoneSecret, _ := newKeys(t, "phone")
	sealed, err := Seal([]byte(strings.Repeat("position ", 445)), fixture(t, "server-public.asc"), phoneSecret)
	if err != nil {
		t.Fatal(err)
	}
	if len(sealed) > 1500 {
		t.Fatalf("%d characters: not compressed", len(sealed))
	}
}
