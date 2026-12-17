package cryptoutils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"

	"github.com/envcrypts/envcrypt-cli/internal/config"
	"github.com/google/uuid"
	"golang.org/x/crypto/hkdf"
)

const (
	prkWrapInfo         = "envcrypt-prk-wrap"
	recoverySessionInfo = "envcrypt-recovery-session"
)

func seal(key, data []byte) ([]byte, []byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}

	return gcm.Seal(nil, nonce, data, nil), nonce, nil
}

func open(key, encryptedData, nonce []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	if len(nonce) != gcm.NonceSize() {
		return nil, errors.New("invalid nonce length")
	}

	return gcm.Open(nil, nonce, encryptedData, nil)
}

type EphemeralKeyPair struct {
	PrivateKey []byte // 32 bytes (destroy after use)
	PublicKey  []byte // 32 bytes (sent to server)
}

func GenerateEphemeralKeyPair() (*EphemeralKeyPair, error) {
	curve := ecdh.X25519()

	priv, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}

	return &EphemeralKeyPair{
		PrivateKey: priv.Bytes(),
		PublicKey:  priv.PublicKey().Bytes(),
	}, nil
}

func X25519SharedSecret(
	privateKeyBytes []byte,
	peerPublicKeyBytes []byte,
) ([]byte, error) {

	if len(privateKeyBytes) != 32 {
		return nil, errors.New("invalid private key length")
	}
	if len(peerPublicKeyBytes) != 32 {
		return nil, errors.New("invalid public key length")
	}

	curve := ecdh.X25519()

	priv, err := curve.NewPrivateKey(privateKeyBytes)
	if err != nil {
		return nil, err
	}

	pub, err := curve.NewPublicKey(peerPublicKeyBytes)
	if err != nil {
		return nil, err
	}

	// 32-byte shared secret
	return priv.ECDH(pub)
}

func DeriveWrapKey(sharedSecret []byte, info string) ([]byte, error) {
	h := hkdf.New(
		sha256.New,
		sharedSecret,
		nil,
		[]byte(info),
	)

	key := make([]byte, 32)
	if _, err := io.ReadFull(h, key); err != nil {
		return nil, err
	}

	return key, nil
}

type WrappedKey struct {
	WrappedPRK       []byte `json:"wrapped_prk"`        // AES-GCM ciphertext
	WrapNonce        []byte `json:"wrap_nonce"`         // 12 bytes
	WrapEphemeralPub []byte `json:"wrap_ephemeral_pub"` // 32 bytes
}

func WrapPRKForUser(
	prk []byte,
	recipientUserPublicKey []byte,
) (*WrappedKey, error) {

	if len(prk) != 32 {
		return nil, errors.New("invalid PRK length")
	}
	if len(recipientUserPublicKey) != 32 {
		return nil, errors.New("invalid recipient public key length")
	}

	// 1. Generate ephemeral keypair
	ephemeral, err := GenerateEphemeralKeyPair()
	if err != nil {
		return nil, err
	}
	defer zero(ephemeral.PrivateKey)

	// 2. Derive shared secret
	sharedSecret, err := X25519SharedSecret(
		ephemeral.PrivateKey,
		recipientUserPublicKey,
	)
	if err != nil {
		return nil, err
	}

	// 3. Derive symmetric wrap key via HKDF
	wrapKey, err := DeriveWrapKey(sharedSecret, prkWrapInfo)
	if err != nil {
		return nil, err
	}

	// 4. Encrypt PMK using AES-256-GCM
	wrappedPMK, nonce, err := seal(wrapKey, prk)
	if err != nil {
		return nil, err
	}

	return &WrappedKey{
		WrappedPRK:       wrappedPMK,
		WrapNonce:        nonce,
		WrapEphemeralPub: ephemeral.PublicKey,
	}, nil
}

func UnwrapPRK(
	wrapped *WrappedKey,
	userPrivateKey []byte,
) ([]byte, error) {
	return unwrapKey(wrapped, userPrivateKey, prkWrapInfo)
}

func UnwrapRecoverySession(
	wrapped *WrappedKey,
	userPrivateKey []byte,
) (uuid.UUID, error) {
	session, err := unwrapKey(wrapped, userPrivateKey, recoverySessionInfo)
	if err != nil {
		return uuid.Nil, err
	}

	return uuid.FromBytes(session)
}

func unwrapKey(
	wrapped *WrappedKey,
	userPrivateKey []byte,
	info string,
) ([]byte, error) {

	if len(userPrivateKey) != 32 {
		return nil, errors.New("invalid user private key length")
	}

	// 1. Derive shared secret
	sharedSecret, err := X25519SharedSecret(
		userPrivateKey,
		wrapped.WrapEphemeralPub,
	)
	if err != nil {
		return nil, err
	}

	// 2. Derive wrap key
	wrapKey, err := DeriveWrapKey(sharedSecret, info)
	if err != nil {
		return nil, err
	}

	// 3. Decrypt PMK
	return open(wrapKey, wrapped.WrappedPRK, wrapped.WrapNonce)
}

func EncryptENV(prk []byte, data []byte) ([]byte, []byte, error) {
	return seal(prk, data)
}

func DecryptENV(prk []byte, encryptedData []byte, nonce []byte) ([]byte, error) {
	return open(prk, encryptedData, nonce)
}

func zero(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

func GenerateDEK() ([]byte, error) {
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		return nil, err
	}
	return dek, nil
}

func WrapDEK(prk []byte, dek []byte) ([]byte, []byte, error) {
	return seal(prk, dek)
}

func UnwrapDEK(prk []byte, wrappedDEK []byte, dekNonce []byte) ([]byte, error) {
	return open(prk, wrappedDEK, dekNonce)
}

func RewrapDEKs(oldPRK []byte, newPRK []byte, wrappedDEKs []config.WrappedDEK) ([]config.NewWrappedDEK, error) {
	newWrappedDEKs := make([]config.NewWrappedDEK, len(wrappedDEKs))

	for i, wd := range wrappedDEKs {
		// Unwrap the DEK using the old PRK
		dek, err := UnwrapDEK(oldPRK, wd.WrappedDEK, wd.DekNonce)
		if err != nil {
			return nil, err
		}

		// Rewrap the DEK using the new PRK
		newWrapped, newNonce, err := WrapDEK(newPRK, dek)
		if err != nil {
			return nil, err
		}

		newWrappedDEKs[i] = config.NewWrappedDEK{
			EnvVersionID:  wd.EnvVersionID,
			NewWrappedDEK: newWrapped,
			NewDekNonce:   newNonce,
		}
	}

	return newWrappedDEKs, nil
}
