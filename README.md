# endurocron-openpgp

OpenPGP for the [Endurocron](https://endurocron.nz) iOS app: a thin wrapper around
[GopenPGP](https://github.com/ProtonMail/gopenpgp) v3, built with gomobile into `EndurocronOpenPGP.xcframework`.
During a race the app signs each rider position with the phone's own key and encrypts it to the server's key; the
server (Bouncy Castle) opens it. The Android app does the same with Bouncy Castle, so both phones write the same
format:

- Keys: OpenPGP v4, an Ed25519 signing key with an X25519 encryption subkey.
- Messages: one-pass signed (SHA-256), ZIP-compressed when both keys list it, encrypted with AES-256 and an
  integrity check (SEIPD), ASCII-armoured.

## API

Package `pgp` (Swift sees `PgpNewDeviceKey`, `PgpSeal`, ...; errors are thrown):

| Function | What it does |
|---|---|
| `NewDeviceKey(userID) (secretKey, error)` | A new phone key pair, armoured, no passphrase (the app keeps it in the Keychain) |
| `PublicKey(secretKey) (publicKey, error)` | The public half, to register with the server |
| `Fingerprint(key) (string, error)` | The primary key's fingerprint, upper-case hex |
| `Seal(data, recipientPublicKey, signerSecretKey) (message, error)` | Sign, compress, encrypt |
| `Open(message, recipientSecretKey, senderPublicKey) (data, error)` | Decrypt; fails unless signed by the sender and unchanged |

## Build and test

```sh
go test ./...                     # any OS; needs the Go version in go.mod (GOTOOLCHAIN downloads it)
scripts/build-xcframework.sh      # macOS with Xcode: build/EndurocronOpenPGP.xcframework.zip and its SHA-256
```

CI tests every push on Linux and builds the xcframework on macOS. A tag `vX.Y.Z` publishes the zip and its SHA-256 as
a release (see Trust).

## Interop fixtures

`testdata/` is shared with the Endurocron repo (`apps/server/src/test/resources/openpgp-interop/`, its
`OpenPgpInteropTest`): the `server-*` keys and `feed-from-server.msg` are made by Bouncy Castle, the `ios-*` key and
`event-from-ios.msg` by this library. All keys in it are test keys, never used by a phone or a server. To make them
again: the Endurocron test writes the server key (`ENDUROCHRON_OPENPGP_FIXTURES=<dir>`), `go run ./cmd/fixtures
testdata` writes the phone side, the Endurocron test runs again for the feed message, then copy the directory to both
repos.

## Trust

Only the owner can change this repository; anyone can read it, fork it or propose a change, which the owner reviews.

- `main` can't be force-pushed or deleted, and a release tag (`v*`) can't be moved or deleted once pushed.
- Releases are immutable: once published, their files can't be replaced.
- Workflows get a read-only token unless a job asks for more. Only GitHub's own actions may run, pinned by commit.
  A first-time contributor's pull request runs no workflow until the owner approves it.
- Dependencies come from the Go module proxy and are checked against `go.sum` (`go mod verify` in CI);
  `govulncheck` checks the code paths used on every push and Dependabot reports known vulnerabilities.
- Each release's zip has a build attestation: proof that this repository's workflow built it from the tagged commit.
  The app pins the version and the zip's SHA-256 in its own repo and refuses any other file. Check by hand with
  `gh attestation verify EndurocronOpenPGP.xcframework.zip -R pampanz/endurocron-openpgp`.

## Licence

MIT (see `LICENSE`). GopenPGP and go-crypto are MIT and BSD-3-Clause.
