package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sklad_products/database"
	"sklad_products/models"
	"sklad_products/storage"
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

	category1 := models.Category{
		ID:          1,
		Name:        "Молочные продукты",
		Description: "Молоко, сыр, йогурты",
	}

	category2 := models.Category{
		ID:          2,
		Name:        "Выпечка",
		Description: "Хлебобулочные и кондитерские изделия",
	}

	product1 := models.Product{
		ID:          1,
		Name:        "Молоко",
		Description: "Молоко 3.2%",
		Price:       95,
		Quantity:    20,
		CategoryID:  1,
		IsActive:    true,
	}

	product2 := models.Product{
		ID:          2,
		Name:        "Хлеб",
		Description: "Белый хлеб",
		Price:       55,
		Quantity:    15,
		CategoryID:  2,
		IsActive:    true,
	}

	dbProducts, err := storage.GetProducts(db)

	if err != nil {
		fmt.Println("Ошибка получения продуктов из БД:", err)
	} else {
		fmt.Println("Продукты из базы данных:")

		for _, product := range dbProducts {
			fmt.Println(product.ID, product.Name, product.Price)
		}
	}

	dbProduct, err := storage.GetProductByID(db, 1)

	if err != nil {
		fmt.Println("Ошибка поиска продукта в БД:", err)
	} else {
		fmt.Println("Найденный продукт в БД:", dbProduct.Name)

		dbProduct.Price = 150

		err = storage.UpdateProductDB(db, dbProduct)

		if err != nil {
			fmt.Println("Ошибка обновления продукта в БД:", err)
		} else {
			fmt.Println("Цена продукта обновлена")
		}
	}

	deleteTest := models.Product{
		Name:     "Груша",
		Price:    100,
		Quantity: 10,
		IsActive: true,
	}

	err = storage.CreateProduct(db, &deleteTest)

	if err != nil {
		fmt.Println("Ошибка создания тестового продукта:", err)
	} else {
		err = storage.DeleteProductDB(db, deleteTest.ID)

		if err != nil {
			fmt.Println("Ошибка уудаления продукта из БД:", err)
		} else {
			fmt.Println("Продукт успешно удален из БД")
		}
	}

	dbCategories, err := storage.GetCategories(db)

	if err != nil {
		fmt.Println("Ошибка получения категорий из БД:", err)
	} else {
		fmt.Println("Категории из базы данных:")

		for _, category := range dbCategories {
			fmt.Println(category.ID, category.Name)
		}
	}

	dbCategory, err := storage.GetCategoryByID(db, 1)

	if err != nil {
		fmt.Println("Ошибка поиска категорий в БД:", err)
	} else {
		fmt.Println("Найденная категория в БД:", dbCategory.Name)

		dbCategory.Name = "Фрукты и ягоды"
		dbCategory.Description = "Свежие фрукты и ягоды"

		err = storage.UpdateCategoryDB(db, dbCategory)

		if err != nil {
			fmt.Println("Ошибка обновления категории в БД:", err)
		} else {
			fmt.Println("Категория успешно обновлена в БД")
		}
	}

	deleteTestCategory := models.Category{
		Name:        "Напитки",
		Description: "Соки и вода",
	}

	err = storage.CreateCategory(db, &deleteTestCategory)

	if err != nil {
		fmt.Println("Ошибка создания тестовой категории:", err)
	} else {
		err = storage.DeleteCategoryDB(db, deleteTestCategory.ID)

		if err != nil {
			fmt.Println("Ошибка удаления категории из БД:", err)
		} else {
			fmt.Println("Категория успешно удалена из БД")
		}
	}

	var stock models.StockManager = &product1

	fmt.Println("Количество молока до поставки:", product1.Quantity)

	err = stock.AddQuantity(10)

	if err != nil {
		fmt.Println("Ошибка", err)
	}

	fmt.Println("Количество молока после поставки:", product1.Quantity)

	err = product1.RemoveQuantity(5)

	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Println("Товар успешно списан")
		fmt.Println("Остаток молока:", product1.Quantity)
	}

	categories := []models.Category{category1, category2}

	category3 := models.Category{
		ID:          3,
		Name:        "Овощи",
		Description: "Свежие овощи",
	}

	categories, err = storage.AddCategory(categories, category3)

	if err != nil {
		fmt.Println("Ошбка:", err)
	} else {
		fmt.Println("Категория успешно добавлена")
	}

	fmt.Println("Всего категорий:", len(categories))

	foundCategory, err := storage.FindCategoryByID(categories, 3)

	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Println("Найденная категория:", foundCategory.Name)
		fmt.Println("Описание:", foundCategory.Description)
	}

	updatedCategory := models.Category{
		ID:          3,
		Name:        "Овощи и фрукты",
		Description: "Свежие овощи и фрукты",
	}

	err = storage.UpdateCategory(categories, updatedCategory)

	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Println("Категория успешно обновлена")
	}

	categories, err = storage.DeleteCategory(categories, 3)

	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Println("Категория успешно удалена")
	}

	fmt.Println("Всего категорий после удаления:", len(categories))

	products := []models.Product{product1, product2}

	product3 := models.Product{
		ID:          3,
		Name:        "Сыр",
		Description: "Сыр российский",
		Price:       250,
		Quantity:    12,
		CategoryID:  1,
		IsActive:    true,
	}

	products, err = storage.AddProduct(products, product3)

	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Println("Продукт успешно добавлен")
	}

	fmt.Println("Всего видов продуктов:", len(products))

	foundProduct, err := storage.FindProductByID(products, 2)

	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Println("Найденный продукт:", foundProduct.Name)
		fmt.Println("Цена:", foundProduct.Price, "руб.")
		fmt.Println("Количество:", foundProduct.Quantity, "шт.")
	}

	updatedProduct := models.Product{
		ID:          2,
		Name:        "Хлеб",
		Description: "Белый хлеб",
		Price:       67,
		Quantity:    30,
		CategoryID:  2,
		IsActive:    true,
	}

	err = storage.UpdateProduct(products, updatedProduct)

	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Println("Продукт успешно обновлен")
	}

	products, err = storage.DeleteProduct(products, 3)

	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Println("Продукт успешно удален")
	}

	fmt.Println("Всего видов продукта после удаления:", len(products))

	categoryMap := createCategoryMap(categories)

	showCategories(categories)
	showProducts(products, categoryMap)

	http.HandleFunc("/", homeHandler)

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

func showCategories(categories []models.Category) {
	fmt.Println("Категории:")

	for _, category := range categories {
		fmt.Println("Название:", category.Name)
		fmt.Println("Описание:", category.Description)
	}
}

func showProducts(products []models.Product, categoryMap map[models.CategoryID]string) {
	fmt.Println("Продукты:")

	for _, product := range products {
		if product.IsActive {
			fmt.Println("Название:", product.Name)
			fmt.Println("Цена:", product.Price, "руб.")
			fmt.Println("Количество:", product.Quantity, "шт.")

			categoryName, ok := categoryMap[product.CategoryID]

			if ok {
				fmt.Println("Категория:", categoryName)
			} else {
				fmt.Println("Категория не найдена")
			}
		} else {
			fmt.Println("Товар", product.Name, "недоступен для покупки")
		}
	}
}

func createCategoryMap(categories []models.Category) map[int]string {
	categoryMap := make(map[models.CategoryID]string)

	for _, category := range categories {
		categoryMap[category.ID] = category.Name
	}
	return categoryMap
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "Добро пожаловать на склад продуктов!")
}
