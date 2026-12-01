package storage

import (
	"errors"
	"sklad_products/models"

	"gorm.io/gorm"
)

func AddToCart(db *gorm.DB, userID models.UserID, productID models.ProductID, quantity int) error {
	if quantity <= 0 || productID <= 0 || userID <= 0 {
		return errors.New("Некорректные данные")
	}

	product, err := GetProductByID(db, productID)
	if err != nil {
		return err
	}

	if !product.IsActive {
		return errors.New("Продукт недоступен для покупки")
	}

	var item models.CartItem

	err = db.Where("user_id = ? AND product_id = ?", userID, productID).First(&item).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		if quantity > product.Quantity {
			return errors.New("Недостаточно продукта на складе")
		}

		item = models.CartItem{
			UserID:    userID,
			ProductID: productID,
			Quantity:  quantity,
		}

		return db.Create(&item).Error
	}

	if err != nil {
		return err
	}

	if quantity > product.Quantity-item.Quantity {
		return errors.New("Недостаточно продукта на складе")
	}

	item.Quantity += quantity

	return db.Save(&item).Error
}

func GetCartItems(db *gorm.DB, userID models.UserID) ([]models.CartItem, error) {
	var items []models.CartItem

	err := db.Where("user_id = ?", userID).Find(&items).Error

	return items, err
}

func DeleteCartItem(db *gorm.DB, userID models.UserID, itemID int) error {
	if itemID <= 0 || userID <= 0 {
		return errors.New("Некорректные данные")
	}

	result := db.Where("id = ? AND user_id = ?", itemID, userID).Delete(&models.CartItem{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func CheckoutCart(db *gorm.DB, userID models.UserID) error {
	if userID <= 0 {
		return errors.New("Некорректный ID пользователя")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		items, err := GetCartItems(tx, userID)
		if err != nil {
			return err
		}

		if len(items) == 0 {
			return errors.New("Корзина пуста")
		}

		for _, item := range items {
			product, err := GetProductByID(tx, item.ProductID)
			if err != nil {
				return err
			}

			err = product.RemoveQuantity(item.Quantity)
			if err != nil {
				return err
			}

			err = UpdateProductDB(tx, product)
			if err != nil {
				return err
			}
		}

		return tx.Where("user_id = ?", userID).
			Delete(&models.CartItem{}).Error
	})
}
