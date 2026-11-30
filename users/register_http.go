package users

import (
	"encoding/json"
	"net/http"

	"gorm.io/gorm"
)

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func RegisterHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		var request RegisterRequest

		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		err := json.NewDecoder(r.Body).Decode(&request)

		if err != nil {
			http.Error(w, "Некорректные данные", http.StatusBadRequest)
			return
		}

		err = RegisterUser(db, request.Username, request.Password)

		if err != nil {
			http.Error(w, "Не удалось зарегистрировать пользователя", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("Пользователь успешно зарегистрирован"))

	}
}
