package cmd

import (
	"errors"
	"fmt"
	"os"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/envcrypts/envcrypt-cli/internal/app"
	"github.com/envcrypts/envcrypt-cli/internal/config"
	"github.com/envcrypts/envcrypt-cli/internal/tui"
	"github.com/spf13/cobra"
)

func pickProject(cmd *cobra.Command, title string, adminOnly bool) (string, error) {
	message, hint := "project is required in non-interactive mode", "Pass the project name as an argument"
	if cmd.Flags().Lookup("project") != nil {
		hint = "Use --project to select a project"
	}
	if !tui.IsInteractive() {
		return "", tui.Error(message, nil, hint)
	}

	var resp *config.ListProjectResponse
	err := tui.RunActionWithSpinner("Loading projects...", func() error {
		var listErr error
		resp, listErr = Application.ListProjects(cmd.Context())
		return listErr
	})
	if err != nil {
		return "", tui.Error("failed to fetch projects", err)
	}

	var names []string
	for _, p := range resp.Projects {
		if !p.IsRevoked && (p.Role == "admin" || !adminOnly) {
			names = append(names, p.Name)
		}
	}
	if len(names) == 0 {
		return "", tui.Error("no projects to choose from", nil, "Run 'envcrypt create' to make one")
	}

	defaultProject := ""
	if repo, err := getRepoFromGit(); err == nil {
		defaultProject = path.Base(repo)
	}

	name, err := tui.RunPickerWithDefault(title, names, defaultProject)
	return name, handlePromptError(err, message, hint)
}

func pickServiceRole(cmd *cobra.Command) (string, error) {
	message, hint := "service role is required in non-interactive mode", "Pass its principal, like repo:acme/backend:ref:refs/heads/main"
	if !tui.IsInteractive() {
		return "", tui.Error(message, nil, hint)
	}

	roles, err := Application.ListServiceRoles(cmd.Context())
	if err != nil {
		return "", tui.Error("failed to fetch service roles", err)
	}
	if len(roles) == 0 {
		return "", tui.Error("no service roles to choose from", nil, "Run 'envcrypt service-role create' to make one")
	}

	principals := make([]string, len(roles))
	for i, role := range roles {
		principals[i] = role.RepoPrincipal
	}

	current, _, _, _ := DetectGitContext()
	principal, err := tui.RunPickerWithDefault("Select a service role", principals, current)
	return principal, handlePromptError(err, message, hint)
}

func loadVersions(cmd *cobra.Command, projectName, envName string) ([]app.DecryptedEnvVersion, error) {
	var versions []app.DecryptedEnvVersion
	err := tui.RunActionWithSpinner(fmt.Sprintf("Loading versions of %s/%s...", projectName, envName), func() error {
		var pullErr error
		versions, pullErr = Application.PullAllEnv(cmd.Context(), projectName, envName)
		return pullErr
	})
	if err != nil {
		return nil, tui.Error("failed to fetch environment versions", err)
	}
	if len(versions) == 0 {
		return nil, tui.Error("no versions found for this environment", nil)
	}

	sort.Slice(versions, func(i, j int) bool {
		return versions[i].Version > versions[j].Version
	})
	return versions, nil
}

func pickVersion(title string, versions []app.DecryptedEnvVersion, current int32) (int, error) {
	labels := make([]string, len(versions))
	for i, v := range versions {
		labels[i] = fmt.Sprintf("v%d", v.Version)
		if v.Version == current {
			labels[i] += "  (Current)"
		}
		if v.Err != nil {
			labels[i] += "  (Unreadable)"
		}
	}

	picked, err := tui.RunPicker(title, labels)
	if err != nil {
		return 0, handlePromptError(err, "version selection is required in non-interactive mode", "Pass the version as an argument")
	}
	return int(versions[slices.Index(labels, picked)].Version), nil
}

func parseVersion(arg string) (int, error) {
	version, err := strconv.Atoi(strings.TrimPrefix(arg, "v"))
	if err != nil {
		return 0, tui.Error(fmt.Sprintf("invalid version %q", arg), nil, "Use a number like 3")
	}
	return version, nil
}

func findVersion(versions []app.DecryptedEnvVersion, version int) (map[string]string, error) {
	for _, v := range versions {
		if int(v.Version) == version {
			if v.Err != nil {
				return nil, tui.Error(fmt.Sprintf("version %d can't be read", version), v.Err)
			}
			return v.Env, nil
		}
	}
	return nil, tui.Error(fmt.Sprintf("version %d not found", version), nil)
}

func versionSuffix(version int32) string {
	if version == 0 {
		return ""
	}
	return fmt.Sprintf(" as v%d", version)
}

func mapEnvReadError(path string, err error) error {
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("env file %q does not exist", path)
	}
	if errors.Is(err, os.ErrPermission) {
		return fmt.Errorf("permission denied reading env file %q", path)
	}
	return fmt.Errorf("failed to read env file %q: %w", path, err)
}

func resolveEnvFile(flagPath string) (string, error) {
	// Explicit flag always wins
	if flagPath != "" {
		if fileExists(flagPath) {
			return flagPath, nil
		}
		return "", fmt.Errorf("env file %q does not exist", flagPath)
	}

	if fileExists(".env") {
		return ".env", nil
	}

	return "", errors.New("no .env file found")
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func handlePromptError(err error, message, hint string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, tui.ErrNonInteractive) {
		return tui.Error(message, nil, hint)
	}
	if errors.Is(err, tui.ErrCancelled) {
		return tui.Cancelled()
	}
	return tui.Error("prompt failed", err)
}
