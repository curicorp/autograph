package utils

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

const (
	ENV_KEY_ENVIRONMENT   = "ENVIRONMENT"
	ENV_KEY_DOCKER_SOCKET = "SOCKET"
	ENV_KEY_PORT          = "PORT"
	ENV_KEY_OUTPUT_DIR    = "OUTPUT_DIR"
)

const (
	ENV_BACKEND_PRODUCTION  = "production"
	ENV_BACKEND_DEVELOPMENT = "development"
)

func MustGetEnvironment(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic(fmt.Sprintf("This env var has no value available: %v", key))
	}
	return value
}

func GetBackendEnvironment() string {
	return MustGetEnvironment(ENV_KEY_ENVIRONMENT)
}

func GetPort() string {
	return os.Getenv(ENV_KEY_PORT)

}

func GetBaseDir() (string, error) {

	outputDir := os.Getenv(ENV_KEY_OUTPUT_DIR)

	if outputDir == "" {
		homeDir, err := os.UserHomeDir()

		if err != nil {
			return "", err
		}
		chosenPath := fmt.Sprintf("%s/.local/share/autograph", homeDir)
		return chosenPath, nil
	}

	absDir, err := filepath.Abs(outputDir)

	if err != nil {
		return "", err
	}

	return absDir, nil
}

func GetRepoDir() (string, error) {
	base, err := GetBaseDir()
	if err != nil {
		return "", err
	}

	return base + "/repos", nil
}

func ValidateMandatoryEnvVars() {
	GetBackendEnvironment()
	_, err := GetBaseDir()
	if err != nil {
		slog.Error("Failed to get base directory to for autograph to store repositories in", "error", err)
		os.Exit(1)
	}
}
