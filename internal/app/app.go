package app

import (
	"context"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/envcrypts/envcrypt-cli/internal/client"
	"github.com/envcrypts/envcrypt-cli/internal/config"
	cryptoutils "github.com/envcrypts/envcrypt-cli/internal/crypto"
	"github.com/google/uuid"
	"github.com/spf13/viper"
	"github.com/zalando/go-keyring"
)

type App struct {
	HttpClient *client.Client
}

const defaultHTTPTimeout = 30 * time.Second

func NewApp(baseUrl string) *App {
	timeout := defaultHTTPTimeout
	if envTimeout := os.Getenv("ENVCRYPT_HTTP_TIMEOUT"); envTimeout != "" {
		if parsed, err := time.ParseDuration(envTimeout); err == nil {
			timeout = parsed
		}
	}

	httpClient := client.NewClient(baseUrl, &http.Client{Timeout: timeout})
	return &App{
		HttpClient: httpClient,
	}
}

func (app *App) SetBaseURL(url string) {
	app.HttpClient.SetBaseURL(url)
}

func (app *App) BaseURL() string {
	return app.HttpClient.BaseURL()
}

func currentUser() (string, uuid.UUID, error) {
	email := viper.GetString("user.email")
	uid, err := uuid.Parse(viper.GetString("user.id"))
	if err != nil || email == "" {
		return "", uuid.Nil, client.ErrNotLoggedIn
	}

	return email, uid, nil
}

func currentUserKey() (uuid.UUID, []byte, error) {
	email, uid, err := currentUser()
	if err != nil {
		return uuid.Nil, nil, err
	}

	privateKey, err := cryptoutils.LoadPrivateKey(email)
	if errors.Is(err, keyring.ErrNotFound) {
		return uuid.Nil, nil, client.ErrNotLoggedIn
	}

	return uid, privateKey, err
}

func (app *App) openProject(ctx context.Context, path, projectName string) (*config.GetMemberProjectResponse, []byte, error) {
	uid, privateKey, err := currentUserKey()
	if err != nil {
		return nil, nil, err
	}

	projectRequest := config.GetMemberProjectRequest{
		ProjectName: projectName,
		UserId:      uid,
	}

	var projectResponse config.GetMemberProjectResponse
	if err := app.HttpClient.Do(ctx, "POST", path, projectRequest, &projectResponse, true); err != nil {
		return nil, nil, err
	}

	prk, err := cryptoutils.UnwrapPRK(&cryptoutils.WrappedKey{
		WrappedPRK:       projectResponse.WrappedPRK,
		WrapNonce:        projectResponse.WrapNonce,
		WrapEphemeralPub: projectResponse.EphemeralPublicKey,
	}, privateKey)
	if err != nil {
		return nil, nil, errors.New("your key can't open this project, ask its admin to grant you access again")
	}

	return &projectResponse, prk, nil
}
