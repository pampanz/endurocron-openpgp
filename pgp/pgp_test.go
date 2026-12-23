package pgp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func newKeys(t *testing.T, name string) (secret, public string) {
	t.Helper()
	secret, err := NewDeviceKey(name)
	if err != nil {
		t.Fatal(err)
	}
	public, err = PublicKey(secret)
	if err != nil {
		t.Fatal(err)
	}
	return secret, public
}

// changed flips one base64 character in the middle of an armoured message's body.
func changed(armored string) string {
	i := strings.Index(armored, "\n\n") + 40
	c := byte('A')
	if armored[i] == 'A' {
		c = 'B'
	}
	return armored[:i] + string(c) + armored[i+1:]
}

func TestSealedPositionOpensWithTheRightKeys(t *testing.T) {
	phoneSecret, phonePublic := newKeys(t, "phone")
	serverSecret, serverPublic := newKeys(t, "server")
	event := fixture(t, "event.json")

	sealed, err := Seal([]byte(event), serverPublic, phoneSecret)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(sealed, "-----BEGIN PGP MESSAGE-----") {
		t.Fatalf("not armoured: %.40s", sealed)
	}
	data, err := Open(sealed, serverSecret, phonePublic)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != event {
		t.Fatalf("opened %q", data)
	}
}

func TestSealedPositionsAreCompressed(t *testing.T) {
	phoneSecret, _ := newKeys(t, "phone")
	_, serverPublic := newKeys(t, "server")
	// 4,000 bytes of repeated text: about 5,800 characters uncompressed, well under 1,500 compressed.
	sealed, err := Seal([]byte(strings.Repeat("position ", 445)), serverPublic, phoneSecret)
	if err != nil {
		t.Fatal(err)
	}
	if len(sealed) > 1500 {
		t.Fatalf("%d characters: not compressed", len(sealed))
	}
}

func TestChangedOrWronglySignedMessagesAreRefused(t *testing.T) {
	phoneSecret, phonePublic := newKeys(t, "phone")
	serverSecret, serverPublic := newKeys(t, "server")
	_, otherPublic := newKeys(t, "someone else")
	sealed, err := Seal([]byte("position"), serverPublic, phoneSecret)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(changed(sealed), serverSecret, phonePublic); err == nil {
		t.Fatal("a changed message was opened")
	}
	if _, err := Open(sealed, serverSecret, otherPublic); err == nil {
		t.Fatal("a message signed by another key was accepted")
	}
	if _, err := Open(sealed, phoneSecret, serverPublic); err == nil {
		t.Fatal("opened with a key it wasn't encrypted to")
	}
}

func TestKeysHaveTheShapeTheServerExpects(t *testing.T) {
	_, public := newKeys(t, "phone")
	fingerprint, err := Fingerprint(public)
	if err != nil {
		t.Fatal(err)
	}
	if len(fingerprint) != 40 || strings.ToUpper(fingerprint) != fingerprint {
		t.Fatalf("fingerprint %q: want 40 upper-case hex characters (v4)", fingerprint)
	}
}

// Interop with the server's Bouncy Castle (endurochron OpenPgpInteropTest has the other direction).

func TestOpensTheFeedSealedByBouncyCastle(t *testing.T) {
	data, err := Open(fixture(t, "feed-from-server.msg"), fixture(t, "ios-secret.asc"), fixture(t, "server-public.asc"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != fixture(t, "feed.json") {
		t.Fatalf("opened %q", data)
	}
}

func TestRefusesAChangedFeedMessage(t *testing.T) {
	if _, err := Open(changed(fixture(t, "feed-from-server.msg")), fixture(t, "ios-secret.asc"), fixture(t, "server-public.asc")); err == nil {
		t.Fatal("a changed feed message was opened")
	}
}

func TestSealsForABouncyCastleKey(t *testing.T) {
	// Opening needs Bouncy Castle (endurochron OpenPgpInteropTest); here: the server's key is accepted for sealing.
	if _, err := Seal([]byte("position"), fixture(t, "server-public.asc"), fixture(t, "ios-secret.asc")); err != nil {
		t.Fatal(err)
	}
	fingerprint, err := Fingerprint(fixture(t, "ios-public.asc"))
	if err != nil {
		t.Fatal(err)
	}
	if fingerprint+"\n" != fixture(t, "ios-fingerprint.txt") {
		t.Fatalf("fingerprint %s", fingerprint)
	}
}
