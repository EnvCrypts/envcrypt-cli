package cryptoutils

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/hex"
	"errors"

	"github.com/envcrypts/envcrypt-cli/internal/config"
	"golang.org/x/crypto/argon2"
)

func EncryptPrivateKey(privateKey *ecdh.PrivateKey, password string, argonParams *config.Argon2idParams) (*config.EncryptedPrivateKey, error) {

	// Generating Salt for Argon using crypto/rand
	salt := make([]byte, 16)
	_, err := rand.Read(salt)
	if err != nil {
		return nil, err
	}

	// Create EncryptionKey with the user password
	encryptionKey := argon2.IDKey(
		[]byte(password),
		salt,
		argonParams.Time,
		argonParams.Memory,
		argonParams.Parallelism,
		argonParams.KeyLength,
	)

	// AES_GCM encryption for the private key
	encryptedPrivateKey, nonce, err := seal(encryptionKey, privateKey.Bytes())
	if err != nil {
		return nil, err
	}

	return &config.EncryptedPrivateKey{
		EncryptedUserPrivateKey: encryptedPrivateKey,
		PrivateKeySalt:          salt,
		PrivateKeyNonce:         nonce,
	}, nil
}

func DecryptPrivateKey(
	encryptedPrivateKey *config.EncryptedPrivateKey,
	password string,
	argonParams *config.Argon2idParams,
) ([]byte, error) {

	// Derive the same encryption key using Argon2id
	encryptionKey := argon2.IDKey(
		[]byte(password),
		encryptedPrivateKey.PrivateKeySalt,
		argonParams.Time,
		argonParams.Memory,
		argonParams.Parallelism,
		argonParams.KeyLength,
	)

	// Decrypt (Open = authenticated decrypt)
	plaintextPrivateKey, err := open(
		encryptionKey,
		encryptedPrivateKey.EncryptedUserPrivateKey,
		encryptedPrivateKey.PrivateKeyNonce,
	)
	if err != nil {
		return nil, err
	}

	// X25519 private keys are 32 bytes
	if len(plaintextPrivateKey) != 32 {
		return nil, errors.New("invalid private key length")
	}

	return plaintextPrivateKey, nil
}

func GenerateKeyPair(password string) (*config.KeyPair, error) {
	curve := ecdh.X25519()

	privateKey, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}

	encryptedKey, err := EncryptPrivateKey(privateKey, password, &config.DefaultArgon2Params)
	if err != nil {
		return nil, err
	}

	recoveryKeyBytes := make([]byte, 32)
	if _, err := rand.Read(recoveryKeyBytes); err != nil {
		return nil, err
	}
	recoveryKey := hex.EncodeToString(recoveryKeyBytes)

	recoveryEncKey, err := EncryptPrivateKey(privateKey, recoveryKey, &config.DefaultArgon2Params)
	if err != nil {
		return nil, err
	}

	return &config.KeyPair{
		PrivateKey:     privateKey.Bytes(),
		PublicKey:      privateKey.PublicKey().Bytes(),
		EncKey:         *encryptedKey,
		RecoveryKey:    recoveryKey,
		RecoveryEncKey: *recoveryEncKey,
	}, nil
}

func GenerateServiceRoleKeyPair() (*config.ServiceRoleKeyPair, error) {
	curve := ecdh.X25519()
	privateKey, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}

	return &config.ServiceRoleKeyPair{
		PrivateKey: privateKey.Bytes(),
		PublicKey:  privateKey.PublicKey().Bytes(),
	}, nil
}
