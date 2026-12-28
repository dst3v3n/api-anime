package mysql

import (
	"net"
	"strconv"
	"time"

	"github.com/dst3v3n/api-anime/internal/config"
	mysqldriver "github.com/go-sql-driver/mysql"
)

func formatDSN(cfg config.DBConfig) string {
	c := mysqldriver.NewConfig()
	c.User = cfg.User
	c.Passwd = cfg.Password
	c.Net = "tcp"
	c.Addr = net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	c.DBName = cfg.Database
	c.ParseTime = true
	c.Loc = time.Local

	return c.FormatDSN()
}
