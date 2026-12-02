package web

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"time"

	"sklad_products/models"
	"sklad_products/storage"
	"sklad_products/users"

	"gorm.io/gorm"
)

type ProductView struct {
	Product      models.Product
	CategoryName string
}

type HomeView struct {
	Products   []ProductView
	User       models.User
	IsLoggedIn bool
	IsAdmin    bool
}

func HomeHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		requestDB := db.WithContext(ctx)

		products, err := storage.GetProducts(requestDB)

		if err != nil {
			http.Error(w, "Ошибка получения продуктов", http.StatusInternalServerError)
			return
		}

		categories, err := storage.GetCategories(requestDB)

		if err != nil {
			http.Error(w, "Ошибка получения категорий", http.StatusInternalServerError)
			return
		}

		categoryMap := make(map[int]string)

		for _, category := range categories {
			categoryMap[category.ID] = category.Name
		}

		var productViews []ProductView

		for _, product := range products {
			categoryName, ok := categoryMap[product.CategoryID]

			if !ok {
				categoryName = "Без категории"
			}

			productViews = append(productViews, ProductView{
				Product:      product,
				CategoryName: categoryName,
			})
		}

		user, isLoggedIn := users.GetAuthUser(requestDB, r)

		data := HomeView{
			Products:   productViews,
			User:       user,
			IsLoggedIn: isLoggedIn,
			IsAdmin:    isLoggedIn && user.Role == "admin",
		}

		tmpl, err := template.ParseFiles("templates/index.html")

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
