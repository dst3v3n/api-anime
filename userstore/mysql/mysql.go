package mysql

import (
	apianime "github.com/dst3v3n/api-anime"
	"github.com/dst3v3n/api-anime/internal/adapters/sqlstore/mysql"
)

func New() (apianime.UserStore, error) {
	return mysql.New()
}
