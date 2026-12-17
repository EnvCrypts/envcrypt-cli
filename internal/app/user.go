package app

import (
	"context"
	"errors"

	"github.com/envcrypts/envcrypt-cli/internal/config"
	cryptoutils "github.com/envcrypts/envcrypt-cli/internal/crypto"
	"github.com/google/uuid"
)

func (app *App) wrapKeyForUser(ctx context.Context, prk []byte, email string) (uuid.UUID, *cryptoutils.WrappedKey, error) {
	pubKeyReq := config.UserKeyRequestBody{
		Email: email,
	}

	var pubKeyResp config.UserKeyResponseBody
	if err := app.HttpClient.Do(ctx, "POST", "/users/search", pubKeyReq, &pubKeyResp, true); err != nil {
		return uuid.Nil, nil, err
	}

	wrappedKey, err := cryptoutils.WrapPRKForUser(prk, pubKeyResp.PublicKey)
	if err != nil {
		return uuid.Nil, nil, errors.New("unable to wrap user key")
	}

	return pubKeyResp.UserId, wrappedKey, nil
}

func (app *App) AddUserToProject(ctx context.Context, memberEmail, projectName string) error {
	_, uid, err := currentUser()
	if err != nil {
		return err
	}

	_, prk, err := app.openProject(ctx, "/projects/keys", projectName)
	if err != nil {
		return err
	}

	memberId, memberWrappedKey, err := app.wrapKeyForUser(ctx, prk, memberEmail)
	if err != nil {
		return err
	}

	addReq := config.AddUserToProjectRequest{
		ProjectName:        projectName,
		UserId:             memberId,
		AdminId:            uid,
		WrappedPRK:         memberWrappedKey.WrappedPRK,
		WrapNonce:          memberWrappedKey.WrapNonce,
		EphemeralPublicKey: memberWrappedKey.WrapEphemeralPub,
	}

	var addResp config.AddUserToProjectResponse
	return app.HttpClient.Do(ctx, "POST", "/projects/addUser", addReq, &addResp, true)
}

func (app *App) RevokeAccess(ctx context.Context, projectName, userEmail string) error {
	_, uid, err := currentUser()
	if err != nil {
		return err
	}

	revokeRequest := config.SetAccessRequest{
		ProjectName: projectName,
		UserEmail:   userEmail,
		AdminId:     uid,
		IsRevoked:   true,
	}

	var revokeResp config.SetAccessResponse
	return app.HttpClient.Do(ctx, "POST", "/projects/access", revokeRequest, &revokeResp, true)
}

func (app *App) GiveAccess(ctx context.Context, projectName, userEmail string) error {
	_, uid, err := currentUser()
	if err != nil {
		return err
	}

	_, prk, err := app.openProject(ctx, "/projects/keys", projectName)
	if err != nil {
		return err
	}

	_, memberWrappedKey, err := app.wrapKeyForUser(ctx, prk, userEmail)
	if err != nil {
		return err
	}

	setAccessRequest := config.SetAccessRequest{
		ProjectName:        projectName,
		UserEmail:          userEmail,
		AdminId:            uid,
		IsRevoked:          false,
		WrappedPRK:         memberWrappedKey.WrappedPRK,
		WrapNonce:          memberWrappedKey.WrapNonce,
		EphemeralPublicKey: memberWrappedKey.WrapEphemeralPub,
	}
	var setAccessResp config.SetAccessResponse
	return app.HttpClient.Do(ctx, "POST", "/projects/access", setAccessRequest, &setAccessResp, true)
}
