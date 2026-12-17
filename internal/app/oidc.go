package app

import (
	"context"

	"github.com/envcrypts/envcrypt-cli/internal/config"
	"github.com/google/uuid"
)

func (app *App) GetSessionID(ctx context.Context, oidcToken string) (*uuid.UUID, *uuid.UUID, error) {

	var githubOIDCRequest = config.GithubOIDCLoginRequest{
		IDToken: oidcToken,
	}
	var githubOIDCResponse config.GithubOIDCLoginResponse
	err := app.HttpClient.Do(ctx, "POST", "/oidc/github", githubOIDCRequest, &githubOIDCResponse, false)
	if err != nil {
		return nil, nil, err
	}

	return &githubOIDCResponse.SessionID, &githubOIDCResponse.ProjectID, nil
}

func (app *App) PullEnvForCI(ctx context.Context, projectID, sessionID uuid.UUID, envName string, prk []byte) (map[string]string, error) {
	envRequest := config.GetEnvForCIRequest{
		ProjectId: projectID,
		SessionId: sessionID,
		EnvName:   envName,
	}

	var envResponse config.GetEnvResponse
	err := app.HttpClient.Do(ctx, "POST", "/env/ci/search", envRequest, &envResponse, false)
	if err != nil {
		return nil, err
	}

	return decryptEnv(prk, envResponse)
}
