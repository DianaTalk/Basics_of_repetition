package main

import (
	"fmt"
	"sort"
)

// Обявим функцию для сортировки ключей мапы
func getSortedKeys3(collection map[string]string) []string {
	//Создадим нулевой слайс, в который позднее добавим ключи мапы. make(t Type, size ...Type) Type
	keys := make([]string, 0)

	//Переберем ключи мапы и добавим в наш нулевой слайс. append (slice[]Type, elems ...Type) []Type
	for key := range collection {
		keys = append(keys, key)
	}

	//Отсортируем ключи с помощью функции Strings из пакета sort. sort.Strings(x, []string)
	sort.Strings(keys)

	return keys
}

func main() {
	friends := map[string]string{
		"Серёга": "Омск",
		"Соня":   "Москва",
		"Дима":   "Челябинск",
		"Айгуль": "Казань",
		"Алёна":  "Белгород",
		"Даниил": "Санкт-Петербург",
		"Лев":    "Тула",
		"Валера": "Сыктывкар",
		"Антон":  "Ялта",
		"Карен":  "Краснодар",
	}

	friendsName := getSortedKeys3(friends)

	for _, name := range friendsName {
		fmt.Println(name, "живёт в городе:", friends[name])
	}
}
