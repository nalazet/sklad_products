package users

import (
	"encoding/json"
	"fmt"
	"net/http"

	"gorm.io/gorm"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func LoginHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		var request LoginRequest

		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		err := json.NewDecoder(r.Body).Decode(&request)

		if err != nil {
			http.Error(w, "Некорректные данные", http.StatusBadRequest)
			return
		}

		user, err := LoginUser(db, request.Username, request.Password)

		if err != nil {
			fmt.Println("Ошибка входа:", err)
			http.Error(w, "Не удалось войти в аккаунт", http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(user)
	}
}
