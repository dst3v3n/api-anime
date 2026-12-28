package sqlite

import (
	"path/filepath"

	sqlstore "github.com/dst3v3n/api-anime/internal/adapters/sql"
	"github.com/dst3v3n/api-anime/internal/adapters/sql/models"
	apperrors "github.com/dst3v3n/api-anime/internal/domain/errors"
	"github.com/dst3v3n/api-anime/internal/ports"
	gsqlite "github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const serviceName = "sqlite"

func New() (ports.SQLPort, error) {
	const op = "New"

	path, err := resolveDir()
	if err != nil {
		return nil, err
	}

	pathDB := filepath.Join(path, "database.db")

	dsn := pathDB + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"

	db, err := gorm.Open(gsqlite.Open(dsn), &gorm.Config{
		TranslateError: true,
		Logger:         logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, apperrors.E(serviceName, op, apperrors.KindConfig, err)
	}

	store := sqlstore.NewUserStore(db)

	if err := migrate(db); err != nil {
		_ = store.Close()
		return nil, apperrors.E(serviceName, op, apperrors.KindConfig, err)
	}

	return store, nil
}

func migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&models.User{}); err != nil {
		return err
	}
	return db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS uq_users_single_admin ON users(role) WHERE role = 'admin'").Error
}
