package web

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"sklad_products/models"
	"sklad_products/storage"

	"gorm.io/gorm"
)

func CreateCategoryHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimSpace(r.FormValue("name"))
		description := r.FormValue("description")

		if name == "" {
			http.Error(w, "Название категории не может быть пустым", http.StatusBadRequest)
			return
		}

		category := models.Category{
			Name:        name,
			Description: description,
		}

		err := storage.CreateCategory(db, &category)

		if err != nil {
			http.Error(w, "Ошибка добавления категории", http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}
func EditCategoryHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.URL.Query().Get("id"))

		if err != nil || id <= 0 {
			http.Error(w, "Некорректный ID категории", http.StatusBadRequest)
			return
		}

		category, err := storage.GetCategoryByID(db, id)

		if err != nil {
			http.Error(w, "Категория не найдена", http.StatusNotFound)
			return
		}

		if r.Method == http.MethodGet {
			tmpl, err := template.ParseFiles("templates/category_edit.html")

			if err != nil {
				http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
				return
			}

			err = tmpl.Execute(w, category)

			if err != nil {
				fmt.Println("Ошибка отображения страницы:", err)
			}

			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimSpace(r.FormValue("name"))
		description := r.FormValue("description")

		if name == "" {
			http.Error(w, "Название категории не может быть пустым", http.StatusBadRequest)
			return
		}

		category.Name = name
		category.Description = description

		err = storage.UpdateCategoryDB(db, category)

		if err != nil {
			http.Error(w, "Ошибка редактирования категории", http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}

func DeleteCategoryHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		id, err := strconv.Atoi(r.URL.Query().Get("id"))

		if err != nil || id <= 0 {
			http.Error(w, "Некорректный ID категории", http.StatusBadRequest)
			return
		}

		err = storage.DeleteCategoryDB(db, id)

		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}
