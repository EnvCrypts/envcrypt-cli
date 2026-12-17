package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	appDir := filepath.Join(dir, "envcrypt")
	if err := os.MkdirAll(appDir, 0700); err != nil {
		return "", err
	}

	return filepath.Join(appDir, "config.yaml"), nil
}

func Load() error {
	path, err := configPath()
	if err != nil {
		return err
	}
	viper.SetConfigFile(path)

	// Defaults
	viper.SetDefault("api.base_url", "https://api-envcrypt.vijayvenkatj.in")

	// Allow ENV override (ENVCRYPT_USER_EMAIL, etc.)
	viper.SetEnvPrefix("envcrypt")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// Read if exists (don’t fail if missing)
	if err := viper.ReadInConfig(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("could not read %s: %w", path, err)
	}

	return nil
}

func Save(settings map[string]string) error {
	path, err := configPath()
	if err != nil {
		return err
	}

	file := viper.New()
	file.SetConfigFile(path)
	file.SetConfigPermissions(0600)
	if err := file.ReadInConfig(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	for key, value := range settings {
		file.Set(key, value)
		viper.Set(key, value)
	}

	tempPath := fmt.Sprintf("%s.%d.yaml", path, os.Getpid())
	defer os.Remove(tempPath)
	if err := file.WriteConfigAs(tempPath); err != nil {
		return err
	}

	return os.Rename(tempPath, path)
}

func SaveBackendURL(url string) error {
	url = strings.TrimSpace(url)
	if err := validateBackendURL(url); err != nil {
		return err
	}

	return Save(map[string]string{"api.base_url": url})
}

func validateBackendURL(raw string) error {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("invalid backend URL: use a full URL like https://api.example.com or http://localhost:8081")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("invalid backend URL: scheme must be http or https")
	}
	return nil
}
