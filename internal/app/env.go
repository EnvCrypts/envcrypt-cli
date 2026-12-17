package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/envcrypts/envcrypt-cli/internal/config"
	cryptoutils "github.com/envcrypts/envcrypt-cli/internal/crypto"
)

func (app *App) PushEnv(ctx context.Context, projectName, envName string, envMap map[string]string) (int32, error) {
	_, uid, err := currentUser()
	if err != nil {
		return 0, err
	}

	data, err := cryptoutils.PrepareEnvForStorage(envMap)
	if err != nil {
		return 0, err
	}

	project, prk, err := app.openProject(ctx, "/projects/get", projectName)
	if err != nil {
		return 0, err
	}

	// generate new DEK
	dek, err := cryptoutils.GenerateDEK()
	if err != nil {
		return 0, errors.New("could not generate DEK")
	}

	// encrypt using DEK and store the nonce, ciphertext
	encryptedData, nonce, err := cryptoutils.EncryptENV(dek, data)
	if err != nil {
		return 0, errors.New("could not encrypt data")
	}

	// wrap DEK with PMK
	wrappedDEK, dekNonce, err := cryptoutils.WrapDEK(prk, dek)
	if err != nil {
		return 0, errors.New("could not wrap DEK")
	}

	createRequest := config.AddEnvRequest{
		ProjectId:         project.ProjectId,
		UserId:            uid,
		EnvName:           envName,
		CipherText:        encryptedData,
		Nonce:             nonce,
		WrappedDEK:        wrappedDEK,
		DekNonce:          dekNonce,
		EncryptionVersion: 2,
		PRKVersion:        project.PRKVersion,
		Metadata:          config.Metadata{Type: "env_created"},
	}

	var createResponse config.AddEnvResponse
	if err := app.HttpClient.Do(ctx, "POST", "/env/create", createRequest, &createResponse, true); err != nil {
		return 0, err
	}

	return createResponse.Version, nil
}

func (app *App) PullEnv(ctx context.Context, projectName, envName string) (map[string]string, error) {
	email, _, err := currentUser()
	if err != nil {
		return nil, err
	}

	project, prk, err := app.openProject(ctx, "/projects/get", projectName)
	if err != nil {
		return nil, err
	}

	envRequest := config.GetEnvRequest{
		ProjectId: project.ProjectId,
		Email:     email,
		EnvName:   envName,
	}

	var envResponse config.GetEnvResponse
	if err := app.HttpClient.Do(ctx, "POST", "/env/search", envRequest, &envResponse, true); err != nil {
		return nil, err
	}

	return decryptEnv(prk, envResponse)
}

func decryptEnv(prk []byte, env config.GetEnvResponse) (map[string]string, error) {
	dek, err := cryptoutils.UnwrapDEK(prk, env.WrappedDEK, env.DekNonce)
	if err != nil {
		return nil, errors.New("could not unwrap target DEK")
	}

	envBytes, err := cryptoutils.DecryptENV(dek, env.CipherText, env.Nonce)
	if err != nil {
		return nil, errors.New("could not decrypt data with DEK")
	}

	envMap, err := cryptoutils.ReadCompressedEnv(envBytes)
	if err != nil {
		return nil, fmt.Errorf("could not parse environment variables: %w", err)
	}

	return envMap, nil
}

type DecryptedEnvVersion struct {
	Version  int32
	Metadata config.Metadata
	Env      map[string]string
	Err      error
}

func (app *App) PullAllEnv(ctx context.Context, projectName, envName string) ([]DecryptedEnvVersion, error) {
	email, _, err := currentUser()
	if err != nil {
		return nil, err
	}

	project, prk, err := app.openProject(ctx, "/projects/get", projectName)
	if err != nil {
		return nil, err
	}

	envRequest := config.GetEnvVersionsRequest{
		ProjectId: project.ProjectId,
		EnvName:   envName,
		Email:     email,
	}
	var envResponse config.GetEnvVersionsResponse
	if err := app.HttpClient.Do(ctx, "POST", "/env/search/all", envRequest, &envResponse, true); err != nil {
		return nil, err
	}

	envs := make([]DecryptedEnvVersion, len(envResponse.EnvVersions))
	for i, ver := range envResponse.EnvVersions {
		envMap, err := decryptEnv(prk, ver.GetEnvResponse)

		envs[i] = DecryptedEnvVersion{
			Version:  ver.Version,
			Metadata: ver.Metadata,
			Env:      envMap,
			Err:      err,
		}
	}

	return envs, nil
}

func (app *App) RollbackEnv(ctx context.Context, projectName, envName string, version *int32) (int32, error) {
	email, uid, err := currentUser()
	if err != nil {
		return 0, err
	}

	// Get Project ID
	projectRequest := config.GetMemberProjectRequest{
		ProjectName: projectName,
		UserId:      uid,
	}
	var project config.GetMemberProjectResponse
	if err := app.HttpClient.Do(ctx, "POST", "/projects/get", projectRequest, &project, true); err != nil {
		return 0, err
	}

	// Get the ENV for rollback
	envRequest := config.GetEnvRequest{
		ProjectId: project.ProjectId,
		Email:     email,
		EnvName:   envName,
		Version:   version,
	}
	var env config.GetEnvResponse
	if err := app.HttpClient.Do(ctx, "POST", "/env/search", envRequest, &env, true); err != nil {
		return 0, err
	}

	// Push the rollback env
	createRequest := config.AddEnvRequest{
		ProjectId:         project.ProjectId,
		UserId:            uid,
		EnvName:           envName,
		CipherText:        env.CipherText,
		Nonce:             env.Nonce,
		WrappedDEK:        env.WrappedDEK,
		DekNonce:          env.DekNonce,
		EncryptionVersion: env.EncryptionVersion,
		PRKVersion:        project.PRKVersion,
		Metadata:          config.Metadata{Type: "env_rollback"},
	}
	var createResponse config.AddEnvResponse
	if err := app.HttpClient.Do(ctx, "POST", "/env/create", createRequest, &createResponse, true); err != nil {
		return 0, err
	}

	return createResponse.Version, nil
}
