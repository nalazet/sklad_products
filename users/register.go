package users

import (
	"errors"
	"sklad_products/models"
	"sklad_products/storage"
	"strings"

	"gorm.io/gorm"
)

func RegisterUser(db *gorm.DB, username string, password string) error {
	username = strings.TrimSpace(username)

	if username == "" {
		return errors.New("Логин не может быть пустым")
	}

	if len([]rune(password)) < 8 {
		return errors.New("Пароль должен содержать минимум 8 символов")
	}

	if len(password) > 72 {
		return errors.New("Пароль не должен превышать 72 байта")
	}

	_, err := storage.GetUserByUsername(db, username)

	if err == nil {
		return errors.New("Пользователь с таким логином уже существует")
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	hash, err := HashPassword(password)

	if err != nil {
		return err
	}

	user := models.User{
		Username:     username,
		PasswordHash: hash,
		Role:         "client",
	}

	return storage.CreateUser(db, &user)
}
