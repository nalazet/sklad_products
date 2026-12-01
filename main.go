package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"sklad_products/database"
	"sklad_products/models"
	"sklad_products/storage"
	"sklad_products/users"

	"gorm.io/gorm"
)

func main() {

	db, err := database.Connect()

	if err != nil {
		fmt.Println("Ошибка подключения к базе данных:", err)
		return
	}

	fmt.Println("База данных успешно подключена:", db != nil)

	err = database.Migrate(db)

	if err != nil {
		fmt.Println("Ошибка создания таблиц:", err)
		return
	}

	fmt.Println("Таблицы успешно созданы")

	http.HandleFunc("/", homeHandler(db))
	http.HandleFunc("/admin", adminHandler(db))

	http.HandleFunc("/admin/products/create", createProductHandler(db))
	http.HandleFunc("/admin/products/edit", editProductHandler(db))
	http.HandleFunc("/admin/products/delete", deleteProductHandler(db))

	http.HandleFunc("/admin/categories/create", createCategoryHandler(db))
	http.HandleFunc("/admin/categories/edit", editCategoryHandler(db))
	http.HandleFunc("/admin/categories/delete", deleteCategoryHandler(db))

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/register", users.RegisterHandler(db))
	http.HandleFunc("/login", users.LoginHandler(db))

	http.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		products, err := storage.GetProducts(db)

		if err != nil {
			http.Error(w, "Ошибка получения продуктов", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		err = json.NewEncoder(w).Encode(products)

		if err != nil {
			fmt.Println("Ошибка преобразования продуктов в JSON:", err)
		}
	})

	http.HandleFunc("/categories", func(w http.ResponseWriter, r *http.Request) {
		categories, err := storage.GetCategories(db)

		if err != nil {
			http.Error(w, "Ошибка получения категорий", http.StatusInternalServerError)
			return

		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		err = json.NewEncoder(w).Encode(categories)

		if err != nil {
			fmt.Println("Ошибка преобразования категорий в JSON:", err)
		}
	})

	fmt.Println("Сервер запущен: http://localhost:8080")

	err = http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
	}
}

type ProductView struct {
	Product      models.Product
	CategoryName string
}

func homeHandler(db *gorm.DB) http.HandlerFunc {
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

		tmpl, err := template.ParseFiles("templates/index.html")

		if err != nil {
			http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
			return
		}

		err = tmpl.Execute(w, productViews)

		if err != nil {
			fmt.Println("Ошибка отображения страницы:", err)
		}
	}
}

type AdminView struct {
	Products   []models.Product
	Categories []models.Category
}

func adminHandler(db *gorm.DB) http.HandlerFunc {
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

func createProductHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimSpace(r.FormValue("name"))
		description := r.FormValue("description")

		price, err := strconv.Atoi(r.FormValue("price"))

		if err != nil || price <= 0 {
			http.Error(w, "Некорректная цена", http.StatusBadRequest)
			return
		}

		quantity, err := strconv.Atoi(r.FormValue("quantity"))

		if err != nil || quantity < 0 {
			http.Error(w, "Некорректное количество", http.StatusBadRequest)
			return
		}

		categoryID, err := strconv.Atoi(r.FormValue("category_id"))

		if err != nil || categoryID <= 0 {
			http.Error(w, "Некорректный ID категории", http.StatusBadRequest)
			return
		}

		if name == "" {
			http.Error(w, "Название не может быть пустым", http.StatusBadRequest)
			return
		}

		product := models.Product{
			Name:        name,
			Description: description,
			Price:       price,
			Quantity:    quantity,
			CategoryID:  categoryID,
			IsActive:    r.FormValue("is_active") == "on",
		}

		err = storage.CreateProduct(db, &product)

		if err != nil {
			http.Error(w, "Ошибка добавления продукта", http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}

type ProductEditView struct {
	Product    models.Product
	Categories []models.Category
}

func editProductHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.URL.Query().Get("id"))

		if err != nil || id <= 0 {
			http.Error(w, "Некорректный ID продукта", http.StatusBadRequest)
			return
		}

		product, err := storage.GetProductByID(db, id)

		if err != nil {
			http.Error(w, "Продукт не найден", http.StatusNotFound)
			return
		}

		if r.Method == http.MethodGet {
			categories, err := storage.GetCategories(db)
			if err != nil {
				http.Error(w, "Ошибка получения категорий", http.StatusInternalServerError)
				return
			}
			data := ProductEditView{
				Product:    product,
				Categories: categories,
			}
			tmpl, err := template.ParseFiles("templates/product_edit.html")

			if err != nil {
				http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
				return
			}

			err = tmpl.Execute(w, data)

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

		price, err := strconv.Atoi(r.FormValue("price"))

		if err != nil || price <= 0 {
			http.Error(w, "Некорректная цена", http.StatusBadRequest)
			return
		}

		quantity, err := strconv.Atoi(r.FormValue("quantity"))

		if err != nil || quantity < 0 {
			http.Error(w, "Некорректное количество", http.StatusBadRequest)
			return
		}

		categoryID, err := strconv.Atoi(r.FormValue("category_id"))

		if err != nil || categoryID <= 0 {
			http.Error(w, "Некорректный ID категории", http.StatusBadRequest)
			return
		}

		if name == "" {
			http.Error(w, "Название не может быть пустым", http.StatusBadRequest)
			return
		}

		product.Name = name
		product.Description = description
		product.Price = price
		product.Quantity = quantity
		product.CategoryID = categoryID
		product.IsActive = r.FormValue("is_active") == "on"

		err = storage.UpdateProductDB(db, product)

		if err != nil {
			http.Error(w, "Ошибка редактирования продукта", http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}

func deleteProductHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		id, err := strconv.Atoi(r.URL.Query().Get("id"))

		if err != nil || id <= 0 {
			http.Error(w, "Некорректный ID продукта", http.StatusBadRequest)
			return
		}

		err = storage.DeleteProductDB(db, id)

		if err != nil {
			http.Error(w, "Ошибка удаления продукта", http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}

func createCategoryHandler(db *gorm.DB) http.HandlerFunc {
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
func editCategoryHandler(db *gorm.DB) http.HandlerFunc {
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

func deleteCategoryHandler(db *gorm.DB) http.HandlerFunc {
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
