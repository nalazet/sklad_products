package users

import (
	"fmt"
	"net/http"
	"time"

	"gorm.io/gorm"
)

func LoginHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			http.ServeFile(w, r, "templates/login.html")
			return
		}

		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		err := r.ParseForm()

		if err != nil {
			http.Error(w, "Некорректные данные", http.StatusBadRequest)
			return
		}

		username := r.PostFormValue("username")
		password := r.PostFormValue("password")

		user, err := LoginUser(db, username, password)

		if err != nil {
			fmt.Println("Ошибка входа:", err)
			http.Error(w, "Не удалось войти в аккаунт", http.StatusUnauthorized)
			return
		}

		sessionID, err := CreateSession(user.ID)

		if err != nil {
			http.Error(w, "Ошибка создания сессии", http.StatusInternalServerError)
			return
		}

		oldCookie, err := r.Cookie("session_id")

		if err == nil {
			DeleteSession(oldCookie.Value)
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    sessionID,
			Path:     "/",
			HttpOnly: true,
			Secure:   r.TLS != nil,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   int((24 * time.Hour).Seconds()),
		})

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
