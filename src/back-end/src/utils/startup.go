package utils

import (
	"fmt"
	"log/slog"
	"os/exec"
	"strconv"
)

const MIN_MAJOR_VERSION = 22

func CheckForNodeVersion() error {
	cmd := exec.Command("node", "--version")
	bytes, err := cmd.CombinedOutput()
	if err != nil {
		return err
	}

	version := string(bytes)

	if version == "" {
		return fmt.Errorf("node version not found")
	}

	majorVersion, err := strconv.ParseInt(string(version[1])+string(version[2]), 10, 32)

	if err != nil {
		return fmt.Errorf("invalid node version: %w", err)
	}

	if majorVersion < MIN_MAJOR_VERSION {
		return fmt.Errorf("node version %d is not supported, we need a minimum of node 22", majorVersion)
	}

	slog.Debug("node version is supported", "version", version)

	return nil
}
