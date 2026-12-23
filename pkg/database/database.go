package database

import (
	"fmt"
	mysqldriver "github.com/go-sql-driver/mysql"
	"net"
	"net/url"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Config represents database configuration
type Config struct {
	SSLMode  string `yaml:"sslmode"`
	Password string `yaml:"password"`
	Driver   string `yaml:"driver" mapstructure:"driver"`
	Host     string `yaml:"host" mapstructure:"host"`
	Port     int    `yaml:"port" mapstructure:"port"`
	Database string `yaml:"database" mapstructure:"database"`
	Username string `yaml:"username" mapstructure:"username"`

	Charset string `yaml:"charset" mapstructure:"charset"`

	MaxIdleConns    int    `yaml:"max_idle_conns" mapstructure:"max_idle_conns"`
	MaxOpenConns    int    `yaml:"max_open_conns" mapstructure:"max_open_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime" mapstructure:"conn_max_lifetime"`
	LogLevel        string `yaml:"log_level" mapstructure:"log_level"`
}

// DB represents the GORM database wrapper
type DB struct {
	db *gorm.DB
}

// New creates a new database instance
func New(cfg *Config) (*DB, error) {
	dsn := buildDSN(cfg)

	var dialector gorm.Dialector
	switch cfg.Driver {
	case "mysql":
		dialector = newMySQLDriver(dsn)
	case "postgres":
		dialector = newPostgresDriver(dsn)
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.Driver)
	}

	logLevel := parseLogLevel(cfg.LogLevel)

	db, err := gorm.Open(dialector, &gorm.Config{TranslateError: true,
		Logger: logger.Default.LogMode(logLevel),
		NowFunc: func() time.Time {
			return time.Now().Local()
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	if cfg.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{db: db}, nil
}

// GormDB returns the underlying gorm.DB instance
func (d *DB) GormDB() *gorm.DB {
	return d.db
}

// Close closes the database connection
func (d *DB) Close() error {
	sqlDB, err := d.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func buildDSN(cfg *Config) string {
	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	if cfg.Driver == "postgres" {
		mode := cfg.SSLMode
		if mode == "" {
			mode = "verify-full"
		}
		u := url.URL{Scheme: "postgres", Host: addr, User: url.UserPassword(cfg.Username, cfg.Password), Path: "/" + cfg.Database, RawQuery: url.Values{"sslmode": {mode}}.Encode()}
		return u.String()
	}
	c := mysqldriver.NewConfig()
	c.User, c.Passwd, c.Net, c.Addr, c.DBName = cfg.Username, cfg.Password, "tcp", addr, cfg.Database
	c.ParseTime = true
	c.Loc = time.Local
	if cfg.Charset != "" {
		c.Params = map[string]string{"charset": cfg.Charset}
	}
	return c.FormatDSN()
}

func parseLogLevel(level string) logger.LogLevel {
	switch level {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "warn":
		return logger.Warn
	case "info":
		return logger.Info
	default:
		return logger.Warn
	}
}
