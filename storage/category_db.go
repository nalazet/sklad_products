package storage

import (
	"sklad_products/models"

	"gorm.io/gorm"
)

func CreateCategory(db *gorm.DB, category *models.Category) error {
	return db.Create(category).Error
}

func GetCategories(db *gorm.DB) ([]models.Category, error) {
	var categories []models.Category

	err := db.Find(&categories).Error

	return categories, err
}

func GetCategoryByID(db *gorm.DB, id models.CategoryID) (models.Category, error) {
	var category models.Category

	err := db.First(&category, id).Error

	return category, err
}

func UpdateCategoryDB(db *gorm.DB, category models.Category) error {
	result := db.Model(&models.Category{}).
		Where("id = ?", category.ID).
		Select("Name", "Description").
		Updates(category)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func DeleteCategoryDB(db *gorm.DB, id models.CategoryID) error {
	result := db.Delete(&models.Category{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
