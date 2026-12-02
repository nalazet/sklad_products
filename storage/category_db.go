package storage

import (
	"errors"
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

	if id <= 0 {
		return category, errors.New("Некорректный ID категории")
	}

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
	if id <= 0 {
		return errors.New("Некорректный ID категории")
	}

	var count int64

	err := db.Model(&models.Product{}).
		Where("category_id = ?", id).
		Count(&count).Error

	if err != nil {
		return err
	}

	if count > 0 {
		return errors.New("Нельзя удалить категорию, в которой есть продукты")
	}

	result := db.Delete(&models.Category{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
