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
a release; the app downloads a pinned version and checks the SHA-256.

## Interop fixtures

`testdata/` is shared with the Endurocron repo (`apps/server/src/test/resources/openpgp-interop/`, its
`OpenPgpInteropTest`): the `server-*` keys and `feed-from-server.msg` are made by Bouncy Castle, the `ios-*` key and
`event-from-ios.msg` by this library. All keys in it are test keys, never used by a phone or a server. To make them
again: the Endurocron test writes the server key (`ENDUROCHRON_OPENPGP_FIXTURES=<dir>`), `go run ./cmd/fixtures
testdata` writes the phone side, the Endurocron test runs again for the feed message, then copy the directory to both
repos.

## Licence

MIT (see `LICENSE`). GopenPGP and go-crypto are MIT and BSD-3-Clause.
