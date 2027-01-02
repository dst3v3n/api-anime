package config

import (
	"os"
	"path/filepath"

	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/spf13/viper"
)

func bindKeys(v *viper.Viper, keys ...string) {
	for _, k := range keys {
		_ = v.BindEnv(k)
	}
}

func projectRoot() (string, error) {
	// Obtener directorio donde se ejecuto el script
	dir, err := os.Getwd()
	if err != nil {
		return "", apperrors.E("config", "projectRoot", apperrors.KindConfig, err)
	}

	for {
		// buscamos si en el directorio donde estamos existe el go.mod
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		// obtener el directorio padre
		parent := filepath.Dir(dir)

		// validamos si es el mismo directorio que tenemos, eso significa que no existe el go.mod
		if parent == dir {
			return "", apperrors.E("config", "projectRoot", apperrors.KindConfig, os.ErrNotExist)
		}

		dir = parent
	}
}
