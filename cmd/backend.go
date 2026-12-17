package cmd

import (
	"net"
	"net/url"
	"strings"

	"github.com/envcrypts/envcrypt-cli/internal/config"
	"github.com/envcrypts/envcrypt-cli/internal/tui"
)

func backendField() tui.FormField {
	return tui.FormField{
		Label:       "Custom Backend URL (leave blank to keep the current one)",
		Placeholder: Application.BaseURL(),
		Validate:    tui.ValidateBackendURL,
	}
}

func applyBackendURL(backendURL string) error {
	backendURL = strings.TrimSpace(backendURL)
	if backendURL == "" {
		return nil
	}

	if err := tui.ValidateBackendURL(backendURL); err != nil {
		return tui.Error(
			"invalid custom backend URL",
			err,
			"Use a full URL like https://api.example.com or http://localhost:8081",
		)
	}

	if parsed, err := url.Parse(backendURL); err == nil && parsed.Scheme == "http" &&
		parsed.Hostname() != "localhost" && !net.ParseIP(parsed.Hostname()).IsLoopback() {
		tui.Warn("This backend URL is not encrypted, your password can be read on the way. Use https:// if you can")
	}

	if err := config.SaveBackendURL(backendURL); err != nil {
		return tui.Error(
			"failed to save custom backend URL",
			err,
			"Your backend URL could not be written to the local config file",
		)
	}

	if Application != nil {
		Application.SetBaseURL(backendURL)
	}

	return nil
}
