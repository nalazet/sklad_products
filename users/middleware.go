package users

import (
	"net/http"

	"gorm.io/gorm"
)

func RequireAdmin(db *gorm.DB, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, isLoggedIn := GetAuthUser(db, r)

		if !isLoggedIn {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		if user.Role != "admin" {
			http.Error(w, "Доступ запрещён", http.StatusForbidden)
			return
		}

		next(w, r)
	}
}
