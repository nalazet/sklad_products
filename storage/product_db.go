package storage

import (
	"errors"
	"sklad_products/models"

	"gorm.io/gorm"
)

func CreateProduct(db *gorm.DB, product *models.Product) error {
	_, err := GetCategoryByID(db, product.CategoryID)

	if err != nil {
		return err
	}

	return db.Create(product).Error
}

func GetProducts(db *gorm.DB) ([]models.Product, error) {
	var products []models.Product

	err := db.Find(&products).Error

	return products, err
}

func GetProductByID(db *gorm.DB, id models.ProductID) (models.Product, error) {
	var product models.Product

	if id <= 0 {
		return product, errors.New("Некорректный ID продукта")
	}

	err := db.First(&product, id).Error

	return product, err
}

func UpdateProductDB(db *gorm.DB, product models.Product) error {
	_, err := GetCategoryByID(db, product.CategoryID)

	if err != nil {
		return err
	}

	result := db.Model(&models.Product{}).
		Where("id = ?", product.ID).
		Select("Name", "Description", "Price", "Quantity", "Unit", "CategoryID", "IsActive").
		Updates(product)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func DeleteProductDB(db *gorm.DB, id models.ProductID) error {
	if id <= 0 {
		return errors.New("Некорректный ID продукта")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		err := tx.Where("product_id = ?", id).
			Delete(&models.CartItem{}).Error

		if err != nil {
			return err
		}

		result := tx.Delete(&models.Product{}, id)

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errors.New("Продукт не найден")
		}

		return nil
	})
}
