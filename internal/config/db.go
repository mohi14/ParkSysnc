package config

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB(cfg *Config) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.DATABASE_URL), &gorm.Config{
		TranslateError: true,
	})

	if err != nil {
		panic(fmt.Errorf("failed to connect database: %w", err))
	} else {
		println("Database connection successful!")
	}

	return db
}
