package users

import (
	"net/http"

	"sklad_products/models"
	"sklad_products/storage"

	"gorm.io/gorm"
)

func GetAuthUser(db *gorm.DB, r *http.Request) (models.User, bool) {
	cookie, err := r.Cookie("session_id")

	if err != nil {
		return models.User{}, false
	}

	userID, ok := GetSession(cookie.Value)

	if !ok {
		return models.User{}, false
	}

	user, err := storage.GetUserByID(db, userID)

	if err != nil {
		return models.User{}, false
	}

	return user, true
}
