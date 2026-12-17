package cmd

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/envcrypts/envcrypt-cli/internal/tui"
)

func getRepoFromGit() (string, error) {
	out, err := exec.Command("git", "remote", "get-url", "origin").Output()
	if err != nil {
		return "", err
	}

	return repoFromRemote(string(out)), nil
}

func repoFromRemote(remote string) string {
	remote = strings.TrimSuffix(strings.TrimRight(strings.TrimSpace(remote), "/"), ".git")
	parts := strings.FieldsFunc(remote, func(r rune) bool { return r == '/' || r == ':' })

	return strings.Join(parts[max(0, len(parts)-2):], "/")
}

func warnIfNotIgnored(path string) {
	var exitErr *exec.ExitError
	if err := exec.Command("git", "check-ignore", "-q", path).Run(); errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		tui.Warn(path + " is not ignored by git, add it to .gitignore so it never gets committed")
	}
}

func getCurrentBranch() (string, error) {
	out, err := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func buildRepoPrincipal(repo, branch string) string {
	return fmt.Sprintf(
		"repo:%s:ref:refs/heads/%s",
		repo,
		branch,
	)
}

func DetectGitContext() (string, string, string, error) {
	repo, err := getRepoFromGit()
	if err != nil {
		return "", "", "", fmt.Errorf("could not detect git repo")
	}

	branch, err := getCurrentBranch()
	if err != nil {
		return "", "", "", fmt.Errorf("could not detect git branch")
	}

	principal := buildRepoPrincipal(repo, branch)

	return principal, repo, branch, nil
}
