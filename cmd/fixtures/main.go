// Command fixtures writes the GopenPGP side of the interop fixtures shared with the Endurocron repo
// (endurochron: apps/server/src/test/resources/openpgp-interop/, OpenPgpInteropTest):
//
//	go run ./cmd/fixtures testdata
//
// It needs testdata/server-public.asc (made by Bouncy Castle, the server's side) and testdata/event.json, and writes:
// ios-secret.asc, ios-public.asc, ios-fingerprint.txt (this library's phone key) and event-from-ios.msg (event.json
// sealed by the phone for the server). Then the Endurocron test writes feed-from-server.msg with the phone's public
// key; copy the directory to both repos.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pampanz/endurocron-openpgp/pgp"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/fixtures DIR")
		os.Exit(2)
	}
	dir := os.Args[1]
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		check(err)
		return string(b)
	}
	write := func(name, text string, mode os.FileMode) {
		check(os.WriteFile(filepath.Join(dir, name), []byte(text), mode))
		fmt.Println("wrote", filepath.Join(dir, name))
	}

	secret, err := pgp.NewDeviceKey("Endurochron rider ios-fixture")
	check(err)
	public, err := pgp.PublicKey(secret)
	check(err)
	fingerprint, err := pgp.Fingerprint(public)
	check(err)
	sealed, err := pgp.Seal([]byte(read("event.json")), read("server-public.asc"), secret)
	check(err)

	// A test key, made for these fixtures only: never used by a phone.
	write("ios-secret.asc", secret, 0o644)
	write("ios-public.asc", public, 0o644)
	write("ios-fingerprint.txt", fingerprint+"\n", 0o644)
	write("event-from-ios.msg", sealed, 0o644)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
