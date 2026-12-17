package tui

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"

	"github.com/envcrypts/envcrypt-cli/internal/client"
	"github.com/stretchr/testify/require"
)

func TestDescribeError(t *testing.T) {
	const loginHint = "Run 'envcrypt login' to sign in"
	request := func(err error) error {
		return &url.Error{Op: "Post", URL: "https://api.example.com:8443/users/login", Err: err}
	}

	tests := []struct {
		name string
		err  error
		want errorInfo
	}{
		{
			name: "wrapped HTTPError",
			err:  Error("failed to pull", fmt.Errorf("refresh failed: %w", &client.HTTPError{Status: 404, Code: "NOT_FOUND", Message: "Project not found"})),
			want: errorInfo{Message: "Failed to pull", Detail: "Project not found", Hint: "Check the name and try again", Status: 404, Code: "NOT_FOUND"},
		},
		{
			name: "HTTPError without a message never shows its code",
			err:  Error("failed to pull", &client.HTTPError{Status: 500, Code: "INTERNAL_ERROR", RequestID: "abc"}),
			want: errorInfo{Message: "Failed to pull", Hint: "Try again in a moment. If it keeps failing, contact your server admin", Status: 500, Code: "INTERNAL_ERROR", RequestID: "abc"},
		},
		{
			name: "server hint beats the status fallback",
			err:  &client.HTTPError{Status: 403, Message: "No access", Hint: "Request the dev role"},
			want: errorInfo{Message: "No access", Hint: "Request the dev role", Status: 403},
		},
		{
			name: "session code beats the server hint",
			err:  Error("failed to pull", &client.HTTPError{Status: 401, Code: "SESSION_EXPIRED", Message: "Session expired", Hint: "Please log in again"}),
			want: errorInfo{Message: "Failed to pull", Detail: "Session expired", Hint: loginHint, Status: 401, Code: "SESSION_EXPIRED"},
		},
		{
			name: "own hint beats everything",
			err:  Error("failed to pull", client.ErrNotLoggedIn, "Use --token"),
			want: errorInfo{Message: "Failed to pull", Detail: "You are not logged in", Hint: "Use --token", Status: 401, Code: "SESSION_MISSING"},
		},
		{
			name: "ErrNotLoggedIn",
			err:  client.ErrNotLoggedIn,
			want: errorInfo{Message: "You are not logged in", Hint: loginHint, Status: 401, Code: "SESSION_MISSING"},
		},
		{
			name: "unreachable server",
			err:  Error("login failed", request(errors.New("connection refused"))),
			want: errorInfo{Message: "Login failed", Detail: "Could not reach https://api.example.com:8443", Hint: "Check your network connection, or the server URL shown by 'envcrypt status'"},
		},
		{
			name: "timeout",
			err:  Error("login failed", request(context.DeadlineExceeded)),
			want: errorInfo{Message: "Login failed", Detail: "The server took too long to respond", Hint: "Check your network connection and try again"},
		},
		{
			name: "wrapped plain error",
			err:  Error("failed to load env file", errors.New("no .env file found")),
			want: errorInfo{Message: "Failed to load env file", Detail: "no .env file found"},
		},
		{
			name: "detail repeating the message",
			err:  Error("no projects found", errors.New("no projects found")),
			want: errorInfo{Message: "No projects found"},
		},
		{
			name: "plain error",
			err:  errors.New("unknown flag: --bogus"),
			want: errorInfo{Message: "unknown flag: --bogus"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.want.Level = "error"
			require.Equal(t, tt.want, describeError(tt.err))
		})
	}
}
