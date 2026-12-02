package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"time"

	"sklad_products/database"
	"sklad_products/models"
	"sklad_products/storage"
	"sklad_products/users"
	"sklad_products/web"
)

//go:embed static
var staticFiles embed.FS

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

	fmt.Println("Информация о моделях:")

	models.PrintStructInfo(models.Product{})
	models.PrintStructInfo(models.Category{})

	http.HandleFunc("/", web.HomeHandler(db))

	http.HandleFunc("/admin", users.RequireAdmin(db, web.AdminHandler(db)))

	http.HandleFunc("/admin/products/create", users.RequireAdmin(db, web.CreateProductHandler(db)))
	http.HandleFunc("/admin/products/edit", users.RequireAdmin(db, web.EditProductHandler(db)))
	http.HandleFunc("/admin/products/delete", users.RequireAdmin(db, web.DeleteProductHandler(db)))

	http.HandleFunc("/admin/categories/create", users.RequireAdmin(db, web.CreateCategoryHandler(db)))
	http.HandleFunc("/admin/categories/edit", users.RequireAdmin(db, web.EditCategoryHandler(db)))
	http.HandleFunc("/admin/categories/delete", users.RequireAdmin(db, web.DeleteCategoryHandler(db)))

	http.HandleFunc("/corzina", web.CartHandler(db))
	http.HandleFunc("/corzina/add", web.AddToCartHandler(db))
	http.HandleFunc("/corzina/delete", web.DeleteCartItemHandler(db))
	http.HandleFunc("/corzina/checkout", web.CheckoutHandler(db))

	staticFS, err := fs.Sub(staticFiles, "static")

	if err != nil {
		fmt.Println("Ошибка загрузки статических файлов:", err)
		return
	}

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	http.HandleFunc("/register", users.RegisterHandler(db))
	http.HandleFunc("/login", users.LoginHandler(db))
	http.HandleFunc("/logout", users.LogoutHandler)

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

	server := &http.Server{
		Addr:    "localhost:8080",
		Handler: web.LoggingMiddleware(http.DefaultServeMux),
	}

	serverErrors := make(chan error, 1)

	stop := make(chan os.Signal, 1)

	signal.Notify(stop, os.Interrupt)
	defer signal.Stop(stop)

	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err = <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Println("Ошибка работы сервера:", err)
		}

	case sig := <-stop:
		fmt.Println("Получен сигнал операционной системы:", sig)
		fmt.Println("Завершение работы сервера")

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err = server.Shutdown(ctx)

		if err != nil {
			fmt.Println("Ошибка завершения работы сервера:", err)
			server.Close()
			return
		}

		fmt.Println("Сервер успешно остановлен")
	}
}
