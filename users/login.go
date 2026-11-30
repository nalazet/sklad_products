package users

import (
	"errors"
	"sklad_products/models"
	"sklad_products/storage"
	"strings"

	"gorm.io/gorm"
)

func LoginUser(db *gorm.DB, username string, password string) (models.User, error) {
	username = strings.TrimSpace(username)

	if username == "" || password == "" || len(password) > 72 {
		return models.User{}, errors.New("Некорректный логин или пароль")
	}

	user, err := storage.GetUserByUsername(db, username)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.User{}, errors.New("Неверный логин или пароль")
	}

	if err != nil {
		return models.User{}, err
	}

	if !CheckPassword(password, user.PasswordHash) {
		return models.User{}, errors.New("Неверный логин или пароль")
	}

	return user, nil
}
