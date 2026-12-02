package web

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"sklad_products/models"
	"sklad_products/storage"
	"sklad_products/users"

	"gorm.io/gorm"
)

type CartItemView struct {
	Item    models.CartItem
	Product models.Product
	Sum     int
}

type CartView struct {
	Items    []CartItemView
	Total    int
	Username string
	Success  bool
}

func AddToCartHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		user, isLoggedIn := users.GetAuthUser(db, r)

		if !isLoggedIn {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		productID, err := strconv.Atoi(r.FormValue("product_id"))
		if err != nil || productID <= 0 {
			http.Error(w, "Некорректный ID продукта", http.StatusBadRequest)
			return
		}

		quantity, err := strconv.Atoi(r.FormValue("quantity"))
		if err != nil || quantity <= 0 {
			http.Error(w, "Некорректное количество", http.StatusBadRequest)
			return
		}

		err = storage.AddToCart(db, user.ID, productID, quantity)
		if err != nil {
			fmt.Println("Ошибка добавления в корзину:", err)
			http.Error(w, "Не удалось добавить продукт в корзину", http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func CartHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		user, isLoggedIn := users.GetAuthUser(db, r)

		if !isLoggedIn {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		items, err := storage.GetCartItems(db, user.ID)
		if err != nil {
			http.Error(w, "Ошибка получения корзины", http.StatusInternalServerError)
			return
		}

		var itemViews []CartItemView
		total := 0

		for _, item := range items {
			product, err := storage.GetProductByID(db, item.ProductID)
			if err != nil {
				http.Error(w, "Ошибка получения продукта", http.StatusInternalServerError)
				return
			}

			sum := product.Price * item.Quantity

			itemViews = append(itemViews, CartItemView{
				Item:    item,
				Product: product,
				Sum:     sum,
			})

			total += sum
		}

		data := CartView{
			Items:    itemViews,
			Total:    total,
			Username: user.Username,
			Success:  r.URL.Query().Get("success") == "1",
		}

		tmpl, err := template.ParseFiles("templates/corzina.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
			return
		}

		err = tmpl.Execute(w, data)
		if err != nil {
			fmt.Println("Ошибка отображения корзины:", err)
		}
	}
}

func DeleteCartItemHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		user, isLoggedIn := users.GetAuthUser(db, r)

		if !isLoggedIn {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		itemID, err := strconv.Atoi(r.FormValue("item_id"))
		if err != nil || itemID <= 0 {
			http.Error(w, "Некорректный ID позиции", http.StatusBadRequest)
			return
		}

		err = storage.DeleteCartItem(db, user.ID, itemID)
		if err != nil {
			http.Error(w, "Не удалось удалить продукт из корзины", http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/corzina", http.StatusSeeOther)
	}
}

func CheckoutHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		requestDB := db.WithContext(ctx)

		user, isLoggedIn := users.GetAuthUser(requestDB, r)

		if !isLoggedIn {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		err := storage.CheckoutCart(requestDB, user.ID)
		if err != nil {
			fmt.Println("Ошибка оформления заказа:", err)
			http.Error(w, "Не удалось оформить заказ. Проверьте наличие продуктов на складе.", http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/corzina?success=1", http.StatusSeeOther)
	}
}
