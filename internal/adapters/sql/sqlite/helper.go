package sqlite

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	apperrors "github.com/dst3v3n/api-anime/internal/domain/errors"
)

func resolveDir() (string, error) {
	const op = "resolveDir"

	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", apperrors.E(serviceName, op, apperrors.KindConfig, err)
	}

	cliDir := filepath.Join(configDir, ".animecli")
	_, err = os.Stat(cliDir)
	if err == nil {
		return cliDir, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", apperrors.E(serviceName, op, apperrors.KindConfig, err)
	}

	apiDir := filepath.Join(configDir, ".apianime")
	if err := os.MkdirAll(apiDir, 0o750); err != nil {
		return "", apperrors.E(serviceName, op, apperrors.KindConfig, err)
	}

	return apiDir, nil
}
