package tui

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/envcrypts/envcrypt-cli/internal/client"
)

type errorInfo struct {
	Level     string            `json:"level"`
	Message   string            `json:"message"`
	Hint      string            `json:"hint"`
	Detail    string            `json:"detail,omitempty"`
	Status    int               `json:"status,omitempty"`
	Code      string            `json:"code,omitempty"`
	Fields    map[string]string `json:"fields,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}

func describeError(err error) errorInfo {
	info := errorInfo{Level: "error"}
	cause := err

	var uiErr *UIError
	if errors.As(err, &uiErr) {
		cause = uiErr.Err
		info.Hint = uiErr.Hint
		if first, size := utf8.DecodeRuneInString(uiErr.Message); size > 0 {
			info.Message = string(unicode.ToUpper(first)) + uiErr.Message[size:]
		}
	}

	var (
		httpErr *client.HTTPError
		netErr  net.Error
		urlErr  *url.Error
		hint    string
	)
	switch {
	case cause == nil:
	case errors.As(cause, &httpErr):
		info.Message = cmp.Or(info.Message, httpErr.Message)
		info.Detail = httpErr.Message
		info.Status = httpErr.Status
		info.Code = httpErr.Code
		info.Fields = httpErr.Fields
		info.RequestID = httpErr.RequestID
		hint = httpErrorHint(httpErr)
	case errors.Is(cause, context.DeadlineExceeded) || errors.As(cause, &netErr) && netErr.Timeout():
		info.Detail = "The server took too long to respond"
		hint = "Check your network connection and try again"
	case errors.As(cause, &urlErr):
		server := urlErr.URL
		if parsed, err := url.Parse(server); err == nil && parsed.Host != "" {
			server = parsed.Scheme + "://" + parsed.Host
		}
		info.Detail = "Could not reach " + server
		hint = "Check your network connection, or the server URL shown by 'envcrypt status'"
	default:
		info.Detail = cause.Error()
	}

	info.Message = cmp.Or(info.Message, err.Error())
	info.Hint = cmp.Or(info.Hint, hint)
	if strings.EqualFold(info.Detail, info.Message) {
		info.Detail = ""
	}
	return info
}

func httpErrorHint(err *client.HTTPError) string {
	switch {
	case strings.HasPrefix(err.Code, "SESSION_") || err.Code == "REFRESH_TOKEN_INVALID":
		return "Run 'envcrypt login' to sign in"
	case err.Hint != "":
		return err.Hint
	case err.Status == http.StatusUnauthorized:
		return "Run 'envcrypt login' to sign in"
	case err.Status == http.StatusForbidden:
		return "Ask a project admin for access"
	case err.Status == http.StatusNotFound:
		return "Check the name and try again"
	case err.Status >= http.StatusInternalServerError:
		return "Try again in a moment. If it keeps failing, contact your server admin"
	}
	return ""
}

// RenderError prints an error in the active output mode.
func RenderError(err error) {
	if err == nil {
		return
	}

	info := describeError(err)
	if currentMode == ModeJSON {
		JSONData(info)
		return
	}

	var lines []string
	if info.Detail != "" {
		lines = strings.Split(info.Detail, "\n")
	}
	for _, key := range sortedKeys(info.Fields) {
		lines = append(lines, key+": "+info.Fields[key])
	}
	if info.Status >= http.StatusInternalServerError && info.RequestID != "" {
		lines = append(lines, "Request ID: "+info.RequestID)
	}

	printLine(IconCross, info.Message)
	for _, line := range lines {
		fmt.Fprintln(os.Stderr, "    "+line)
	}
	if info.Hint != "" {
		fmt.Fprintf(os.Stderr, "  %s %s\n", IconInfo, StyleInfo.Render(info.Hint))
	}
}
