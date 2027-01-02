package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/dst3v3n/api-anime/internal/adapters/auth"
	"github.com/dst3v3n/api-anime/internal/adapters/cachefactory"
	"github.com/dst3v3n/api-anime/internal/adapters/httpapi"
	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/handlers"
	tioanimehandler "github.com/dst3v3n/api-anime/internal/adapters/httpapi/handlers/tioanime"
	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/router"
	"github.com/dst3v3n/api-anime/internal/config"
	authservice "github.com/dst3v3n/api-anime/internal/domain/services/auth"
	"github.com/dst3v3n/api-anime/internal/domain/services/tioanime"
	"github.com/dst3v3n/api-anime/internal/domain/services/users"
	"github.com/dst3v3n/api-anime/userstore/sqlite"
)

const address = "127.0.0.1:8080"

func main() {
	logger := config.Logging()

	// Infraestructura
	db, err := sqlite.New()
	if err != nil {
		logger.Fatal().Err(err).Msg("no se pudo abrir la base de datos")
	}
	defer db.Close()

	cacheConfig, err := config.GoCacheConfig()
	if err != nil {
		logger.Fatal().Err(err).Msg("configuración de caché inválida")
	}

	storage, err := cachefactory.NewStorage(cacheConfig)
	if err != nil {
		logger.Fatal().Err(err).Msg("no se pudo crear el storage")
	}
	defer storage.Close()

	// Servicios
	token := auth.NewJWTService(storage.Token)
	hasher := auth.New()

	authServices, err := authservice.NewAuthServices(db, hasher, token)
	if err != nil {
		logger.Fatal().Err(err).Msg("no se pudo crear el servicio de autenticación")
	}
	usersServices := users.NewUsersServices(db, hasher, token)
	tioanimeService := tioanime.NewTioanimeService(storage.Cache)

	// HTTP
	engine, err := router.NewRouter(router.Dependencies{
		User:        handlers.NewUsersHandler(usersServices),
		Auth:        handlers.NewAuthHandler(token, authServices),
		Tioanime:    tioanimehandler.NewTioanimeHandler(tioanimeService),
		Token:       token,
		GlobalLimit: storage.Global,
		IPLimit:     storage.IP,
		UserLimit:   storage.User,
		Logger:      logger,
	}).Setup()
	if err != nil {
		logger.Fatal().Err(err).Msg("no se pudo armar el router")
	}

	// Se cancela con Ctrl+C o SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info().Str("address", address).Msg("servidor escuchando")

	// Sin Fatal: así se ejecutan los defer.
	if err := httpapi.New(address, engine).Run(ctx); err != nil {
		logger.Error().Err(err).Msg("el servidor se detuvo con error")
	}
}
