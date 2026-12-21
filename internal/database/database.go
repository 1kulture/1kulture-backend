package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/1kulture/1kulture-backend/internal/config"
	appLogger "github.com/1kulture/1kulture-backend/internal/utils/logger"
)

var DB *gorm.DB

func newGormLogger(environment string) logger.Interface {
	return logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  getLogLevel(environment),
			IgnoreRecordNotFoundError: true,
			Colorful:                  environment != "production",
		},
	)
}

func newPostgresDialector(dsn string) gorm.Dialector {
	// PreferSimpleProtocol disables pgx implicit prepared-statement caching
	// so pooled connections (PgBouncer / Supavisor transaction mode) do not fail with SQLSTATE 42P05.
	return postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	})
}

func newGormConfig(environment string) *gorm.Config {
	return &gorm.Config{
		Logger:                                   newGormLogger(environment),
		PrepareStmt:                              false,
		SkipDefaultTransaction:                   false,
		DisableForeignKeyConstraintWhenMigrating: false,
	}
}

func Init(cfg *config.Config) error {
	var err error

	// Open database connection
	DB, err = gorm.Open(newPostgresDialector(cfg.GetDSN()), newGormConfig(cfg.Environment))
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Get underlying sql.DB to configure connection pool
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Configure connection pool
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	// Enable UUID extension
	if err := DB.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`).Error; err != nil {
		return fmt.Errorf("failed to enable uuid extension: %w", err)
	}

	appLogger.Info("Database connection established successfully")
	return nil
}

func GetDB() *gorm.DB {
	return DB
}

func Close() error {
	if DB == nil {
		return nil
	}
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func getLogLevel(environment string) logger.LogLevel {
	switch environment {
	case "production":
		return logger.Warn
	case "staging":
		return logger.Info
	default:
		return logger.Info
	}
}
