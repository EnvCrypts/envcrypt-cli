package app

import (
	"context"
	"crypto/ecdh"
	"errors"
	"net/http"

	"github.com/envcrypts/envcrypt-cli/internal/client"
	"github.com/envcrypts/envcrypt-cli/internal/config"
	cryptoutils "github.com/envcrypts/envcrypt-cli/internal/crypto"
	"github.com/spf13/viper"
)

func (app *App) Login(ctx context.Context, email, password string) error {

	requestBody := config.LoginRequestBody{
		Email:    email,
		Password: password,
	}

	var responseBody config.LoginResponseBody

	err := app.HttpClient.Do(ctx, "POST", "/users/login", requestBody, &responseBody, false)
	if err != nil {
		return err
	}

	encryptedKey := &config.EncryptedPrivateKey{
		EncryptedUserPrivateKey: responseBody.User.EncryptedUserPrivateKey,
		PrivateKeySalt:          responseBody.User.PrivateKeySalt,
		PrivateKeyNonce:         responseBody.User.PrivateKeyNonce,
	}

	decryptedPrivateKey, err := cryptoutils.DecryptPrivateKey(encryptedKey, password, &config.DefaultArgon2Params)
	if err != nil {
		return err
	}

	err = cryptoutils.SavePrivateKey(email, decryptedPrivateKey)
	if err != nil {
		return err
	}

	return cryptoutils.SaveUser(email, responseBody.User.Id, responseBody.Session)
}

func (app *App) Register(ctx context.Context, email, password string) (*config.KeyPair, error) {
	// Create KeyPair
	keypair, err := cryptoutils.GenerateKeyPair(password)
	if err != nil {
		return nil, err
	}

	requestBody := config.CreateRequestBody{
		Email:                   email,
		Password:                password,
		PublicKey:               keypair.PublicKey,
		EncryptedUserPrivateKey: keypair.EncKey.EncryptedUserPrivateKey,
		PrivateKeySalt:          keypair.EncKey.PrivateKeySalt,
		PrivateKeyNonce:         keypair.EncKey.PrivateKeyNonce,

		RecoveryPrivateKey: keypair.RecoveryEncKey.EncryptedUserPrivateKey,
		RecoverySalt:       keypair.RecoveryEncKey.PrivateKeySalt,
		RecoveryNonce:      keypair.RecoveryEncKey.PrivateKeyNonce,
	}
	var responseBody config.CreateResponseBody

	err = app.HttpClient.Do(ctx, "POST", "/users/create", requestBody, &responseBody, false)
	if err != nil {
		return nil, err
	}

	err = cryptoutils.SavePrivateKey(email, keypair.PrivateKey)
	if err != nil {
		return keypair, err
	}

	return keypair, cryptoutils.SaveUser(email, responseBody.User.Id, responseBody.Session)
}

func (app *App) Logout(ctx context.Context) (bool, error) {
	email, uid, err := currentUser()
	if err != nil {
		return false, err
	}

	var requestBody = config.LogoutRequestBody{
		UserID: uid,
	}
	var responseBody config.LogoutResponseBody
	err = app.HttpClient.Do(ctx, "POST", "/users/logout", requestBody, &responseBody, true)

	var httpErr *client.HTTPError
	revoked := err == nil || (errors.As(err, &httpErr) && httpErr.Status == http.StatusUnauthorized)

	return revoked, errors.Join(cryptoutils.DeletePrivateKey(email), cryptoutils.RemoveUser())
}

func (app *App) RecoverInit(ctx context.Context, email string) (*config.RecoveryInitResponse, error) {
	requestBody := config.RecoveryInitRequest{Email: email}
	var responseBody config.RecoveryInitResponse

	err := app.HttpClient.Do(ctx, "POST", "/users/recovery/init", requestBody, &responseBody, false)
	if err != nil {
		return nil, err
	}
	return &responseBody, nil
}

func (app *App) RecoverComplete(ctx context.Context, email, newPassword string, plaintextPrivateKey []byte, recovery *config.RecoveryInitResponse) error {

	curve := ecdh.X25519()
	privateKey, err := curve.NewPrivateKey(plaintextPrivateKey)
	if err != nil {
		return err
	}

	encryptedNewKey, err := cryptoutils.EncryptPrivateKey(privateKey, newPassword, &config.DefaultArgon2Params)
	if err != nil {
		return err
	}

	if len(recovery.WrappedSession) > 0 {
		session, err := cryptoutils.UnwrapRecoverySession(&cryptoutils.WrappedKey{
			WrappedPRK:       recovery.WrappedSession,
			WrapNonce:        recovery.WrapNonce,
			WrapEphemeralPub: recovery.EphemeralPublicKey,
		}, plaintextPrivateKey)
		if err != nil {
			return err
		}
		viper.Set("user.access_token", session.String())
		viper.Set("user.refresh_token", "")
	}

	completeReq := config.RecoveryCompleteRequest{
		Email:                   email,
		Password:                newPassword,
		EncryptedUserPrivateKey: encryptedNewKey.EncryptedUserPrivateKey,
		PrivateKeySalt:          encryptedNewKey.PrivateKeySalt,
		PrivateKeyNonce:         encryptedNewKey.PrivateKeyNonce,
	}

	var responseBody config.RecoveryCompleteResponse
	err = app.HttpClient.Do(ctx, "POST", "/users/recovery/complete", completeReq, &responseBody, true)
	if errors.Is(err, client.ErrNotLoggedIn) {
		return errors.New("the recovery session expired, run 'envcrypt recover' again")
	}
	return err
}
