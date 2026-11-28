package storage

import (
	"sklad_products/models"

	"gorm.io/gorm"
)

func CreateProduct(db *gorm.DB, product *models.Product) error {
	return db.Create(product).Error
}
