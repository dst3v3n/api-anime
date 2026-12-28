package config

import "fmt"

type config struct {
	AppName       string `mapstructure:"APPNAME"`
	LogEnv        string `mapstructure:"LOGENV"`
	CacheHost     string `mapstructure:"CACHEHOST" json:"-"`
	CachePort     int    `mapstructure:"CACHEPORT" json:"-"`
	CacheUsername string `mapstructure:"CACHEUSERNAME" json:"-"`
	CachePassword string `mapstructure:"CACHEPASSWORD" json:"-"`
	CacheDB       int    `mapstructure:"CACHEDB" json:"-"`
	CacheTTL      int    `mapstructure:"CACHETTL" json:"-"`
	CacheEnabled  bool   `mapstructure:"CACHEENABLED" json:"-"`
	JWTSecret     string `mapstructure:"JWTSECRET" json:"-"`
	DBHost        string `mapstructure:"DBHOST" json:"-"`
	DBPort        int    `mapstructure:"DBPORT" json:"-"`
	DBDatabase    string `mapstructure:"DBDATABASE" json:"-"`
	DBUser        string `mapstructure:"DBUSER" json:"-"`
	DBPassword    string `mapstructure:"DBPASSWORD" json:"-"`
}

type CacheConfig struct {
	Host     string
	Port     int
	Username string `json:"-"`
	Password string `json:"-"`
	DB       int
	TTL      int
	Enabled  bool
}

type DBConfig struct {
	Host     string
	Port     int
	Database string
	User     string `json:"-"`
	Password string `json:"-"`
}

func (c CacheConfig) GoString() string {
	return fmt.Sprintf("%s %d [REDACTED] [REDACTED] %d %d %t", c.Host, c.Port, c.DB, c.TTL, c.Enabled)
}

func (c CacheConfig) String() string {
	return fmt.Sprintf("%s %d [REDACTED] [REDACTED] %d %d %t", c.Host, c.Port, c.DB, c.TTL, c.Enabled)
}

func (c DBConfig) GoString() string {
	return fmt.Sprintf("%s %d %s [REDACTED] [REDACTED]", c.Host, c.Port, c.Database)
}

func (c DBConfig) String() string {
	return fmt.Sprintf("%s %d %s [REDACTED] [REDACTED]", c.Host, c.Port, c.Database)
}
