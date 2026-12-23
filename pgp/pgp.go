// Package pgp seals and opens Endurocron's race positions on iOS with GopenPGP, in exactly the format the Android app
// and the server use (Bouncy Castle): OpenPGP v4 keys with an Ed25519 signing key and an X25519 encryption subkey;
// messages signed (one-pass), compressed, encrypted with AES-256 and an integrity check, ASCII-armoured.
//
// The functions only take and return strings and bytes, so gomobile can bind them for iOS (Swift sees them as
// PgpNewDeviceKey, PgpSeal, ...; errors become thrown errors).
package pgp

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ProtonMail/go-crypto/openpgp/packet"
	"github.com/ProtonMail/gopenpgp/v3/constants"
	"github.com/ProtonMail/gopenpgp/v3/crypto"
	"github.com/ProtonMail/gopenpgp/v3/profile"
)

// The default profile makes v4 keys (Ed25519 + X25519), the shape Bouncy Castle's Pgp.generate makes (RFC9580 would
// make v6 keys, RFC4880 RSA keys); pinned with the module version in go.mod. With ZIP as its compression, so the
// phone's key lists ZIP among its preferences: GopenPGP only compresses a signed message when the signing key
// prefers it.
var handle = crypto.PGPWithProfile(phoneProfile())

func phoneProfile() *profile.Custom {
	p := profile.Default()
	p.CompressionAlgorithm = packet.CompressionZIP
	return p
}

// NewDeviceKey makes this phone's key pair for userID and returns the secret key (armoured, no passphrase: it is
// kept in the iOS Keychain).
func NewDeviceKey(userID string) (string, error) {
	key, err := handle.KeyGeneration().AddUserId(userID, "").New().GenerateKey()
	if err != nil {
		return "", fmt.Errorf("making the key: %w", err)
	}
	return key.Armor()
}

// PublicKey returns the public half of an armoured secret key, armoured, to register with the server.
func PublicKey(secretKey string) (string, error) {
	key, err := crypto.NewKeyFromArmored(secretKey)
	if err != nil {
		return "", fmt.Errorf("reading the key: %w", err)
	}
	return key.GetArmoredPublicKey()
}

// Fingerprint is the key's primary fingerprint in upper-case hex, as the server shows and compares it.
func Fingerprint(armoredKey string) (string, error) {
	key, err := crypto.NewKeyFromArmored(armoredKey)
	if err != nil {
		return "", fmt.Errorf("reading the key: %w", err)
	}
	return strings.ToUpper(key.GetFingerprint()), nil
}

// Seal signs data with signerSecretKey (this phone) and encrypts it to recipientPublicKey (the server), compressed,
// with the integrity check; returns the armoured message.
func Seal(data []byte, recipientPublicKey, signerSecretKey string) (string, error) {
	to, err := crypto.NewKeyFromArmored(recipientPublicKey)
	if err != nil {
		return "", fmt.Errorf("reading the recipient's key: %w", err)
	}
	signer, err := crypto.NewKeyFromArmored(signerSecretKey)
	if err != nil {
		return "", fmt.Errorf("reading the signing key: %w", err)
	}
	// ZIP, as Android's Bouncy Castle (the default profile's "default" is no compression). Positions hold no
	// attacker-chosen text, so compression leaks nothing useful here.
	encryptor, err := handle.Encryption().Recipient(to).SigningKey(signer).CompressWith(constants.ZIPCompression).New()
	if err != nil {
		return "", err
	}
	message, err := encryptor.Encrypt(data)
	if err != nil {
		return "", fmt.Errorf("sealing: %w", err)
	}
	return message.Armor()
}

// Open decrypts an armoured message with recipientSecretKey (this phone) and returns its data only when it is
// signed by senderPublicKey (the server) and unchanged; otherwise an error.
func Open(armored string, recipientSecretKey, senderPublicKey string) ([]byte, error) {
	me, err := crypto.NewKeyFromArmored(recipientSecretKey)
	if err != nil {
		return nil, fmt.Errorf("reading the key: %w", err)
	}
	from, err := crypto.NewKeyFromArmored(senderPublicKey)
	if err != nil {
		return nil, fmt.Errorf("reading the sender's key: %w", err)
	}
	decryptor, err := handle.Decryption().DecryptionKey(me).VerificationKey(from).New()
	if err != nil {
		return nil, err
	}
	result, err := decryptor.Decrypt([]byte(armored), crypto.Armor)
	if err != nil {
		return nil, fmt.Errorf("opening: %w", err)
	}
	if sigErr := result.SignatureError(); sigErr != nil {
		return nil, errors.New("not signed by the expected key")
	}
	return result.Bytes(), nil
}
