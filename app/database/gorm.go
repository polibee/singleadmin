package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"goravel/app/facades"
)

// Config holds GORM connection settings loaded from .env via Goravel config.
type Config struct {
	Connection  string
	Database    string
	Host        string
	Port        string
	Username    string
	Password    string
	SSLMode     string
	SQLiteWAL   bool
	AutoMigrate bool
	LogLevel    string
}

var (
	mu         sync.RWMutex
	instance   *gorm.DB
	migrations []any
)

// RegisterModels registers GORM models for automatic migration.
func RegisterModels(models ...any) {
	mu.Lock()
	defer mu.Unlock()
	migrations = append(migrations, models...)
}

// ConfigFromEnv reads GORM configuration from Goravel's config facade (.env).
func ConfigFromEnv() Config {
	cfg := facades.Config()
	return Config{
		Connection:  strings.ToLower(cfg.GetString("gorm.connection", "sqlite")),
		Database:    cfg.GetString("gorm.database", "./storage/database/app.db"),
		Host:        cfg.GetString("gorm.host", "127.0.0.1"),
		Port:        cfg.GetString("gorm.port", "3306"),
		Username:    cfg.GetString("gorm.username", "root"),
		Password:    cfg.GetString("gorm.password", ""),
		SSLMode:     cfg.GetString("gorm.sslmode", "disable"),
		SQLiteWAL:   cfg.GetBool("gorm.sqlite_wal", true),
		AutoMigrate: cfg.GetBool("gorm.auto_migrate", true),
		LogLevel:    strings.ToLower(cfg.GetString("gorm.log_level", "warn")),
	}
}

// Init opens the GORM database connection using the provided Config and sets the global instance.
func Init(cfg Config) (*gorm.DB, error) {
	db, err := Open(cfg)
	if err != nil {
		return nil, err
	}

	if cfg.AutoMigrate && len(migrations) > 0 {
		if err := db.AutoMigrate(migrations...); err != nil {
			return nil, fmt.Errorf("gorm auto-migrate failed: %w", err)
		}
	}

	mu.Lock()
	instance = db
	mu.Unlock()

	return db, nil
}

// Open creates a new *gorm.DB for sqlite (CGO-free), mysql, or postgres.
func Open(cfg Config) (*gorm.DB, error) {
	gormCfg := &gorm.Config{
		Logger: gormlogger.Default.LogMode(parseLogLevel(cfg.LogLevel)),
	}

	var (
		db  *gorm.DB
		err error
	)

	switch cfg.Connection {
	case "", "sqlite":
		dbPath := cfg.Database
		if dbPath == "" {
			dbPath = "./storage/database/app.db"
		}
		if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file::memory:") {
			dir := filepath.Dir(dbPath)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create sqlite directory %s: %w", dir, err)
			}
		}
		db, err = gorm.Open(sqlite.Open(dbPath), gormCfg)
		if err != nil {
			return nil, fmt.Errorf("open sqlite database: %w", err)
		}
		if sqlDB, sqlErr := db.DB(); sqlErr == nil {
			sqlDB.SetMaxOpenConns(1)
			sqlDB.SetMaxIdleConns(1)
		}
		if cfg.SQLiteWAL && dbPath != ":memory:" {
			db.Exec("PRAGMA journal_mode=WAL;")
			db.Exec("PRAGMA synchronous=NORMAL;")
		}
		db.Exec("PRAGMA busy_timeout=5000;")
		db.Exec("PRAGMA foreign_keys=ON;")

	case "mysql":
		port := cfg.Port
		if port == "" {
			port = "3306"
		}
		dsn := fmt.Sprintf(
			"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.Username, cfg.Password, cfg.Host, port, cfg.Database,
		)
		db, err = gorm.Open(mysql.Open(dsn), gormCfg)
		if err != nil {
			return nil, fmt.Errorf("open mysql database: %w", err)
		}
		configurePool(db)

	case "postgres", "postgresql":
		port := cfg.Port
		if port == "" {
			port = "5432"
		}
		sslMode := cfg.SSLMode
		if sslMode == "" {
			sslMode = "disable"
		}
		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Shanghai",
			cfg.Host, cfg.Username, cfg.Password, cfg.Database, port, sslMode,
		)
		db, err = gorm.Open(postgres.Open(dsn), gormCfg)
		if err != nil {
			return nil, fmt.Errorf("open postgres database: %w", err)
		}
		configurePool(db)

	default:
		return nil, fmt.Errorf("unsupported DB_CONNECTION: %q (supported: sqlite, mysql, postgres)", cfg.Connection)
	}

	return db, nil
}

// DB returns the initialized global GORM instance.
func DB() *gorm.DB {
	mu.RLock()
	defer mu.RUnlock()
	return instance
}

// SetDB overrides the global GORM instance (primarily for tests).
func SetDB(db *gorm.DB) {
	mu.Lock()
	defer mu.Unlock()
	instance = db
}

// Transaction runs fn inside a GORM database transaction.
func Transaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	db := DB()
	if db == nil {
		return fmt.Errorf("gorm database is not initialized")
	}
	return db.WithContext(ctx).Transaction(fn)
}

// HealthCheck verifies database connectivity.
func HealthCheck(ctx context.Context) error {
	db := DB()
	if db == nil {
		return fmt.Errorf("database not initialized")
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// Close closes the underlying SQL connection pool.
func Close() error {
	mu.Lock()
	defer mu.Unlock()
	if instance == nil {
		return nil
	}
	sqlDB, err := instance.DB()
	if err != nil {
		return err
	}
	instance = nil
	return sqlDB.Close()
}

func configurePool(db *gorm.DB) {
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetMaxOpenConns(100)
		sqlDB.SetConnMaxIdleTime(5 * time.Minute)
		sqlDB.SetConnMaxLifetime(time.Hour)
	}
}

func parseLogLevel(level string) gormlogger.LogLevel {
	switch level {
	case "silent":
		return gormlogger.Silent
	case "error":
		return gormlogger.Error
	case "info":
		return gormlogger.Info
	default:
		return gormlogger.Warn
	}
}
