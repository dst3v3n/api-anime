package sqlite

import (
	apianime "github.com/dst3v3n/api-anime"
	"github.com/dst3v3n/api-anime/internal/adapters/sqlstore/sqlite"
)

func New() (apianime.UserStore, error) {
	return sqlite.New()
}
