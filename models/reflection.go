package models

import (
	"fmt"
	"reflect"
)

func PrintStructInfo(model interface{}) {
	modelType := reflect.TypeOf(model)

	if modelType == nil || modelType.Kind() != reflect.Struct {
		fmt.Println("Переданное значение не является структурой")
		return
	}

	fmt.Println("Структура:", modelType.Name())
	fmt.Println("Количество полей:", modelType.NumField())

	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)

		fmt.Println("Поле:", field.Name, "Тип:", field.Type)
	}
}
