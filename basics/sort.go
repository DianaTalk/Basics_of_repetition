package main

import (
	"fmt"
	"sort"
)

// Объявим функцию, которая будет осуществлять сортировку в мапе по ключу
func getSortedKeys(collection map[string]string) []string {
	//Создадим пустой слайс нулевой длины, в который будем добавлять ключи мапы, с помощью функции make. make(t Type, size ...int) Type
	keys := make([]string, 0)
	//Переберем ключи мапы, чтобы добавить их в созданный пустой слайс keys. append(slice []Type, elems ...Type) []Type
	for key := range collection {
		keys = append(keys, key)
	}
	//Сортируем слайс используя функцию Strings из пакета sort. sort.Strings(x []string)
	sort.Strings(keys)
	//Возвращаем отсортированный слайс
	return keys
}

func main() {
	//Объявим мапу для послудующей сортировки
	pokemons := map[string]string{
		"СПРИГАТИТО": "Травяной",
		"ФЛОРАГАТО":  "Травяной",
		"МЯУСКАРАДА": "Травяной",
		"ФУЕКОКО":    "Огненный",
		"КРОКАЛОР":   "Огненный",
		"ЛЕЧОНК":     "Нормальный",
		"ПАВМИ":      "Электрический",
	}

	//Выведем в терминал ключи и значения мапы как есть
	for key, val := range pokemons {
		fmt.Println("Покемон:", key, "тип покемона:", val)
	}

	//Получим отсортированный слайс ключей с помощью функции getSortedKeys.
	namePokemons := getSortedKeys(pokemons)
	//выведем в алфавитном порядке слайс покемонов с их типом
	for _, name := range namePokemons {
		fmt.Println("Покемон:", name, "тип покемона:", pokemons[name])
	}

	favoriteSongs := map[string][]string{
		"Серёга": {"Unforgiven", "Holiday", "Highway to Hell"},
		"Соня":   {"Shake It Out", "The Show Must Go On", "Наше лето"},
		"Дима":   {"Владимирский централ", "Мурка", "Третье сентября"},
	}

	fmt.Println(len(favoriteSongs["Дима"]))

	for _, songs := range favoriteSongs["Соня"] {
		fmt.Println(songs)
	}
}
