package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/envcrypts/envcrypt-cli/internal/config"
	cryptoutils "github.com/envcrypts/envcrypt-cli/internal/crypto"
	"github.com/google/uuid"
	"github.com/spf13/viper"
)

var UserAgent = "envcrypt-cli"

type Client struct {
	baseUrl string
	http    *http.Client
}

func NewClient(baseUrl string, client *http.Client) *Client {
	c := &Client{
		baseUrl: baseUrl,
		http:    client,
	}

	return c
}

func (c *Client) SetBaseURL(url string) {
	c.baseUrl = url
}

func (c *Client) BaseURL() string {
	return c.baseUrl
}

// ErrorDetail represents the structured error body from the server.
type ErrorDetail struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Hint    string            `json:"hint,omitempty"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// ErrorResponse wraps the server error envelope: {"error": {...}}.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

func (c *Client) Do(
	ctx context.Context,
	method string,
	path string,
	body any,
	out any,
	protected bool,
) error {

	err := c.doOnce(ctx, method, path, body, out, protected)
	if err == nil {
		return nil
	}

	var httpErr *HTTPError
	if !errors.As(err, &httpErr) || httpErr.Status != http.StatusUnauthorized {
		return err
	}

	if protected {
		if err := c.Refresh(ctx); err != nil {
			return fmt.Errorf("refresh failed: %w", err)
		}
		return c.doOnce(ctx, method, path, body, out, protected)
	}

	return err
}

func (c *Client) doOnce(
	ctx context.Context,
	method string,
	path string,
	body any,
	out any,
	protected bool,
) error {

	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return err
		}
	}

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		c.baseUrl+path,
		&buf,
	)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", UserAgent)

	if protected {
		token := viper.GetString("user.access_token")
		req.Header.Set("X-Session-ID", token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		errResp := decodeErrorResponse(body)
		if msg := errResp.Error.Message; msg == "" || strings.HasPrefix(msg, "<") {
			errResp.Error.Message = http.StatusText(resp.StatusCode)
		}

		return &HTTPError{
			Status:  resp.StatusCode,
			Code:    errResp.Error.Code,
			Message: errResp.Error.Message,
			Hint:    errResp.Error.Hint,
			Fields:  errResp.Error.Fields,

			RequestID: resp.Header.Get("X-Request-Id"),
		}
	}

	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("%s did not answer like an EnvCrypt server: %w", c.baseUrl, err)
		}
	}

	return nil
}

func (c *Client) Refresh(ctx context.Context) error {

	uid, err := uuid.Parse(viper.GetString("user.id"))
	if err != nil {
		return ErrNotLoggedIn
	}

	refreshToken, err := uuid.Parse(viper.GetString("user.refresh_token"))
	if err != nil {
		return ErrNotLoggedIn
	}

	req := config.RefreshRequestBody{
		UserID:       uid,
		RefreshToken: refreshToken,
	}

	var resp config.RefreshResponseBody

	err = c.doOnce(ctx, "POST", "/users/refresh", req, &resp, false)
	if err != nil {
		return err
	}

	return cryptoutils.SaveSession(resp.Session)
}

type HTTPError struct {
	Status  int
	Code    string
	Message string
	Hint    string
	Fields  map[string]string

	RequestID string
}

var ErrNotLoggedIn = &HTTPError{Status: http.StatusUnauthorized, Code: "SESSION_MISSING", Message: "You are not logged in"}

func (e *HTTPError) Error() string {
	if e == nil {
		return "unknown error"
	}
	if e.Code != "" && e.Message != "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Code != "" {
		return e.Code
	}
	return fmt.Sprintf("HTTP %d", e.Status)
}

func decodeErrorResponse(body []byte) ErrorResponse {
	var errResp ErrorResponse
	if len(body) == 0 {
		return errResp
	}

	if err := json.Unmarshal(body, &errResp); err == nil && (errResp.Error.Code != "" || errResp.Error.Message != "" || errResp.Error.Hint != "" || len(errResp.Error.Fields) > 0) {
		return errResp
	}

	errResp.Error.Message = strings.TrimSpace(string(body))
	return errResp
}
