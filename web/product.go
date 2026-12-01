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

func CreateProductHandler(db *gorm.DB) http.HandlerFunc {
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

		unit := r.FormValue("unit")

		if !isValidUnit(unit) {
			http.Error(w, "Некорректная единица измерения", http.StatusBadRequest)
			return
		}

		product := models.Product{
			Name:        name,
			Description: description,
			Price:       price,
			Quantity:    quantity,
			Unit:        unit,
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

func EditProductHandler(db *gorm.DB) http.HandlerFunc {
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

		unit := r.FormValue("unit")

		if !isValidUnit(unit) {
			http.Error(w, "Некорректная единица измерения", http.StatusBadRequest)
			return
		}

		product.Name = name
		product.Description = description
		product.Price = price
		product.Quantity = quantity
		product.Unit = unit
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

func DeleteProductHandler(db *gorm.DB) http.HandlerFunc {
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

func isValidUnit(unit string) bool {
	switch unit {
	case "шт.", "г", "кг", "мл", "л", "уп.":
		return true
	default:
		return false
	}
}
