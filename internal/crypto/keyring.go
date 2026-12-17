package cryptoutils

import (
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/envcrypts/envcrypt-cli/internal/config"
	"github.com/google/uuid"
	"github.com/zalando/go-keyring"
)

func SavePrivateKey(user string, secret []byte) error {
	encoded := base64.StdEncoding.EncodeToString(secret)
	err := keyring.Set("envcrypt", user, encoded)
	if err != nil {
		return fmt.Errorf("could not save your private key in the system keyring: %w", err)
	}

	return nil
}

func LoadPrivateKey(user string) ([]byte, error) {
	secret, err := keyring.Get("envcrypt", user)
	if err != nil {
		return nil, fmt.Errorf("could not read your private key from the system keyring: %w", err)
	}

	decoded, err := base64.StdEncoding.DecodeString(secret)
	if err != nil {
		return nil, err
	}

	return decoded, nil
}

func DeletePrivateKey(user string) error {
	err := keyring.Delete("envcrypt", user)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}

	return err
}

func SaveUser(email string, id uuid.UUID, session config.SessionBody) error {
	return config.Save(map[string]string{
		"user.email":         email,
		"user.id":            id.String(),
		"user.access_token":  session.AccessToken.String(),
		"user.refresh_token": session.RefreshToken.String(),
	})
}

func SaveSession(session config.SessionBody) error {
	return config.Save(map[string]string{
		"user.access_token":  session.AccessToken.String(),
		"user.refresh_token": session.RefreshToken.String(),
	})
}

func RemoveUser() error {
	return config.Save(map[string]string{
		"user.email":         "",
		"user.id":            "",
		"user.access_token":  "",
		"user.refresh_token": "",
	})
}
