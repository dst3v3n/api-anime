package config

import (
	"github.com/dst3v3n/api-anime/pkg/logger"
	"github.com/rs/zerolog"
)

func Logging() zerolog.Logger {
	_, c, err := loadConfig()
	if err != nil {
		return logger.InitLogger("development", "api-anime", "1.0.0")
	}

	return logger.InitLogger(c.LogEnv, c.AppName, "2.0.0")
}
