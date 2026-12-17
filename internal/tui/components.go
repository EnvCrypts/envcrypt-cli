package tui

import (
	"encoding/base64"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/envcrypts/envcrypt-cli/internal/config"
	cryptoutils "github.com/envcrypts/envcrypt-cli/internal/crypto"
)

// Spacer prints a blank line (suppressed in JSON/quiet mode).
func Spacer() {
	if currentMode == ModeJSON || isQuiet {
		return
	}
	fmt.Fprintln(os.Stderr)
}

// Success prints a success message, dispatched by output mode.
func Success(msg string) { printStatus("success", IconCheck, msg) }

// Info prints an informational message, dispatched by output mode.
func Info(msg string) { printStatus("info", IconInfo, msg) }

// Warn prints a warning message, dispatched by output mode.
func Warn(msg string) { printStatus("warn", IconWarn, msg) }

func printStatus(level string, icon lipgloss.Style, msg string) {
	switch {
	case currentMode == ModeJSON && (level == "success" || level == "cancelled"):
		JSONMessage(os.Stdout, level, msg)
	case isQuiet:
	case currentMode == ModeJSON:
		JSONMessage(os.Stderr, level, msg)
	default:
		printLine(icon, msg)
	}
}

func printLine(icon lipgloss.Style, msg string) {
	if currentMode == ModePlain {
		fmt.Fprint(os.Stderr, PlainTimestamp(), " ")
	}
	fmt.Fprintln(os.Stderr, icon, msg)
}

func printMuted(msg string) {
	if !isQuiet {
		fmt.Fprintln(os.Stderr, StyleMuted.Render(msg))
	}
}

// Error formats an error for display. Supports an optional hint string.
func Error(msg string, err error, hints ...string) error {
	hint := ""
	if len(hints) > 0 {
		hint = hints[0]
	}
	return &UIError{Message: msg, Err: err, Hint: hint}
}

func RenderDiff(diff cryptoutils.DiffingResult, oldMap, newMap map[string]string, showSecrets bool) {
	if len(diff.Added) == 0 && len(diff.Removed) == 0 && len(diff.Modified) == 0 {
		if currentMode == ModeJSON {
			JSONData(map[string]any{"changes": []string{}})
			return
		}
		fmt.Println(StyleMuted.Render("No changes."))
		return
	}

	if currentMode == ModeJSON {
		jsonDiff := map[string]any{
			"added":    diff.Added,
			"removed":  diff.Removed,
			"modified": diff.Modified,
		}
		JSONData(jsonDiff)
		return
	}

	escape := strings.NewReplacer("\n", `\n`, "\r", `\r`, "\t", `\t`).Replace
	value := func(sep, val string) string {
		if !showSecrets {
			return ""
		}
		return sep + escape(val)
	}

	for _, key := range diff.Added {
		fmt.Println(StyleSuccess.Render("+ " + key + value("=", newMap[key])))
	}

	for _, key := range diff.Removed {
		fmt.Println(StyleError.Render("- " + key + value("=", oldMap[key])))
	}

	for _, key := range diff.Modified {
		fmt.Println(StyleWarn.Render("~ " + key + value(": ", oldMap[key]) + value(" → ", newMap[key])))
	}
}

func PrintEnvSummary(env map[string]string) {
	if currentMode == ModeJSON {
		PrintEnvKeys(env)
		return
	}

	if len(env) == 0 {
		Warn("No environment variables found")
		return
	}

	if isQuiet {
		return
	}

	keys := sortedKeys(env)

	Info(StyleMuted.Render(fmt.Sprintf("%d Environment Variables", len(keys))))

	const maxShown = 10
	for i, k := range keys {
		if i == maxShown {
			fmt.Fprintf(os.Stderr, "  %s\n", StyleMuted.Render(fmt.Sprintf("+%d more", len(keys)-maxShown)))
			break
		}
		fmt.Fprintf(os.Stderr, "  %s\n", k)
	}
}

func PrintEnvKeys(env map[string]string) {
	keys := sortedKeys(env)

	if currentMode == ModeJSON {
		JSONData(map[string]any{"count": len(keys), "keys": keys})
		return
	}

	for _, k := range keys {
		fmt.Println(k)
	}
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func PrintServiceRoleSecret(keyPair *config.ServiceRoleKeyPair) {
	pub := base64.StdEncoding.EncodeToString(keyPair.PublicKey)
	priv := base64.StdEncoding.EncodeToString(keyPair.PrivateKey)

	if currentMode == ModeJSON {
		JSONData(map[string]string{
			"public_key":  pub,
			"private_key": priv,
		})
		return
	}

	printLine(IconWarn, "Save these keys now, they are shown only once.\n    The private key belongs in the CI secret ENVCRYPT_SERVICE_ROLE_PRIVATE_KEY.")
	fmt.Fprintln(os.Stderr)
	fmt.Println("ENVCRYPT_SERVICE_ROLE_PUBLIC_KEY=" + pub)
	fmt.Println("ENVCRYPT_SERVICE_ROLE_PRIVATE_KEY=" + priv)
	fmt.Fprintln(os.Stderr)
}

func PrintRecoveryKey(key string) {
	if currentMode == ModeJSON {
		JSONData(map[string]string{"recovery_key": key})
		return
	}

	printLine(IconWarn, "Save this recovery key now, it is never shown again.\n    It is the only way back into your account if you forget your password.")
	fmt.Fprintln(os.Stderr)
	fmt.Println(key)
	fmt.Fprintln(os.Stderr)
}

func PrintServiceRoleDetail(role *config.ServiceRole) {
	if currentMode == ModeJSON {
		JSONData(role)
		return
	}

	fmt.Printf("%s Service Role: %s\n", IconInfo, role.Name)

	fmt.Printf("  %s %s\n", HeaderStyle.Render("ID:"), role.ID)
	fmt.Printf("  %s %s\n", HeaderStyle.Render("Repo:"), role.RepoPrincipal)
	fmt.Printf("  %s %s\n", HeaderStyle.Render("Created By:"), role.CreatedBy)
	fmt.Printf("  %s %s\n", HeaderStyle.Render("Created At:"), role.CreatedAt.Format("2006-01-02 15:04:05"))
}

func PrintServiceRolePermissions(perm *config.ServiceRolePermsResponse, repoPrincipal string) {
	if currentMode == ModeJSON {
		JSONData(map[string]string{
			"repo_principal": repoPrincipal,
			"project":        perm.ProjectName,
			"env":            perm.Env,
		})
		return
	}

	fmt.Printf("%s Permissions for %s\n", IconInfo, repoPrincipal)

	fmt.Printf("  %s %s\n", HeaderStyle.Render("Project:"), perm.ProjectName)
	fmt.Printf("  %s %s\n", HeaderStyle.Render("Env:"), perm.Env)
}
