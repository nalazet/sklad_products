package database

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"sklad_products/models"
)

func Connect() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open("sklad.db"), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	return db, nil
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&models.Category{}, &models.Product{})
}
