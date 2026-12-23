package config

import (
	"github.com/dst3v3n/api-anime/internal/config"
)

func GetConfig() (config.CacheConfig, error) {
	return config.GoCacheConfig()
}
