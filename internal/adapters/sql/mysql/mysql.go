package mysql

import (
	sqlstore "github.com/dst3v3n/api-anime/internal/adapters/sql"
	"github.com/dst3v3n/api-anime/internal/adapters/sql/models"
	"github.com/dst3v3n/api-anime/internal/config"
	apperrors "github.com/dst3v3n/api-anime/internal/domain/errors"
	"github.com/dst3v3n/api-anime/internal/ports"
	mysqldriver "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const serviceName = "mysql"

func New() (ports.SQLPort, error) {
	const op = "New"
	cfg, err := config.GoDBConfig()
	if err != nil {
		return nil, err
	}

	dsn := formatDSN(cfg)

	db, err := gorm.Open(mysqldriver.Open(dsn), &gorm.Config{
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

	if db.Migrator().HasColumn(&models.User{}, "admin_flag") {
		return nil
	}

	return db.Exec("ALTER TABLE users ADD COLUMN admin_flag TINYINT GENERATED ALWAYS AS (IF(role = 'admin', 1, NULL)) STORED, ADD UNIQUE INDEX uq_users_single_admin (admin_flag)").Error
}
