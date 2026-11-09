package database

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"time"
)

func Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Warn), DisableForeignKeyConstraintWhenMigrating: true})
	if err != nil {
		return nil, err
	}
	return configurePool(db, 20, 10)
}

// OpenWithPool opens with a custom pool size so the caller (main) can drive it
// from config without a second import.
func OpenWithPool(dsn string, maxOpen, maxIdle int) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Warn), DisableForeignKeyConstraintWhenMigrating: true})
	if err != nil {
		return nil, err
	}
	return configurePool(db, maxOpen, maxIdle)
}

func configurePool(db *gorm.DB, maxOpen, maxIdle int) (*gorm.DB, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if maxOpen <= 0 {
		maxOpen = 20
	}
	if maxIdle <= 0 {
		maxIdle = 10
	}
	sqlDB.SetMaxOpenConns(maxOpen)
	sqlDB.SetMaxIdleConns(maxIdle)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	return db, nil
}
