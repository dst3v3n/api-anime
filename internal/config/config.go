package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/spf13/viper"
)

func viperConfig(path string) *viper.Viper {
	v := viper.New()
	path = filepath.Join(path, ".env")
	v.SetConfigFile(path)
	v.SetConfigType("env")

	v.SetEnvPrefix("APIANIME")

	bindKeys(v,
		"APPNAME",
		"LOGENV",
		"CACHEHOST",
		"CACHEPORT",
		"CACHEUSERNAME",
		"CACHEPASSWORD",
		"CACHEPASSWORD_FILE",
		"CACHEDB",
		"CACHETTL",
		"CACHEENABLED",
		"JWTSECRET",
		"JWTSECRET_FILE",
		"DBHOST",
		"DBPORT",
		"DBDATABASE",
		"DBUSER",
		"DBPASSWORD",
		"DBPASSWORD_FILE",
	)

	return v
}

func getConfigEnv(v *viper.Viper) (config, error) {
	var config config
	if err := v.ReadInConfig(); err != nil {
		var viperErrFileNotFound viper.ConfigFileNotFoundError
		if !errors.As(err, &viperErrFileNotFound) && !os.IsNotExist(err) {
			return config, apperrors.E("config", "getConfigEnv", apperrors.KindConfig, err)
		}
	}

	if err := v.Unmarshal(&config); err != nil {
		return config, apperrors.E("config", "getConfigEnv", apperrors.KindConfig, err)
	}

	return config, nil
}

func readSecretFile(path string) (string, error) {
	byteFile, err := os.ReadFile(path)
	if err != nil {
		return "", apperrors.E("config", "readSecretFile", apperrors.KindConfig, err)
	}
	stringData := string(byteFile)
	return strings.TrimSpace(stringData), nil
}

func resolveSecret(v *viper.Viper, key, fallBack string) (string, error) {
	if keyPath := v.GetString(key + "_FILE"); keyPath != "" {
		return readSecretFile(keyPath)
	}

	return fallBack, nil
}

func loadConfig() (*viper.Viper, config, error) {
	path, _ := projectRoot()

	v := viperConfig(path)
	v.AutomaticEnv()

	cfg, err := getConfigEnv(v)
	if err != nil {
		return nil, config{}, err
	}

	passwordCache, err := resolveSecret(v, "CACHEPASSWORD", v.GetString("CACHEPASSWORD"))
	if err != nil {
		return nil, config{}, err
	}
	cfg.CachePassword = passwordCache

	passwordDB, err := resolveSecret(v, "DBPASSWORD", v.GetString("DBPASSWORD"))
	if err != nil {
		return nil, config{}, err
	}

	cfg.DBPassword = passwordDB

	return v, cfg, nil
}

func getConfig() (config config, err error) {
	v, config, err := loadConfig()
	if err != nil {
		return config, err
	}

	secret, err := resolveSecret(v, "JWTSECRET", v.GetString("JWTSECRET"))
	if err != nil {
		return config, err
	}
	if len(secret) < 32 {
		return config, apperrors.E("config", "getConfig", apperrors.KindJWT, fmt.Errorf("JWT ausente o menor de 32 bytes (%d)", len(secret)))
	}

	config.JWTSecret = secret

	return config, nil
}

func GoJWTSecret() (string, error) {
	cfg, err := getConfig()
	if err != nil {
		return "", err
	}

	return cfg.JWTSecret, nil
}

func GoCacheConfig() (CacheConfig, error) {
	_, cfg, err := loadConfig()
	if err != nil {
		return CacheConfig{}, err
	}

	if !cfg.CacheEnabled {
		return CacheConfig{Enabled: false}, nil
	}

	if cfg.CacheHost == "" || cfg.CachePort <= 0 {
		return CacheConfig{}, apperrors.E("config", "GoCacheConfig", apperrors.KindConfig,
			fmt.Errorf("host o puerto de caché inválido: %q:%d", cfg.CacheHost, cfg.CachePort))
	}

	return CacheConfig{
		Host:     cfg.CacheHost,
		Port:     cfg.CachePort,
		Username: cfg.CacheUsername,
		Password: cfg.CachePassword,
		DB:       cfg.CacheDB,
		TTL:      cfg.CacheTTL,
		Enabled:  true,
	}, nil
}

func GoDBConfig() (DBConfig, error) {
	_, cfg, err := loadConfig()
	if err != nil {
		return DBConfig{}, err
	}

	return DBConfig{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		Database: cfg.DBDatabase,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
	}, nil
}
