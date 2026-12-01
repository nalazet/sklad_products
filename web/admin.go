package web

import (
	"fmt"
	"html/template"
	"net/http"

	"sklad_products/models"
	"sklad_products/storage"

	"gorm.io/gorm"
)

type AdminView struct {
	Products   []models.Product
	Categories []models.Category
}

func AdminHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		products, err := storage.GetProducts(db)

		if err != nil {
			http.Error(w, "Ошибка получения продуктов", http.StatusInternalServerError)
			return
		}

		categories, err := storage.GetCategories(db)

		if err != nil {
			http.Error(w, "Ошибка получения категорий", http.StatusInternalServerError)
			return
		}

		data := AdminView{
			Products:   products,
			Categories: categories,
		}

		tmpl, err := template.ParseFiles("templates/admin.html")

		if err != nil {
			http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
			return
		}

		err = tmpl.Execute(w, data)

		if err != nil {
			fmt.Println("Ошибка отображения страницы:", err)
		}
	}
}
