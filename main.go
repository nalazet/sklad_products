package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sklad_products/database"
	"sklad_products/storage"
	"sklad_products/users"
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

	http.HandleFunc("/", homeHandler)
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

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	http.ServeFile(w, r, "templates/index.html")
}
