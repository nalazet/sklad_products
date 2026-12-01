package web

import (
	"fmt"
	"html/template"
	"net/http"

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

		user, isLoggedIn := users.GetAuthUser(db, r)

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
