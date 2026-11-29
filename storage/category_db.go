package storage

import (
	"sklad_products/models"

	"gorm.io/gorm"
)

func CreateCategory(db *gorm.DB, category *models.Category) error {
	return db.Create(category).Error
}
