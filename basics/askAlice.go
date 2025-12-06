package main

import (
	"fmt"
	"sort"
	"strings"
)

// Объявим мапу Database
var Database = map[string]string{
	"Серёга": "Омск",
	"Соня":   "Москва",
	"Дима":   "Челябинск",
	"Алина":  "Красноярск",
	"Егор":   "Пермь",
	"Коля":   "Екатеринбург",
}

// Объявим функцию для сортировки мапы по ключу
func getSortedKeys4(collection map[string]string) []string {
	//Объявим нулевой слайс. make(t Type, size ...Type) Type
	keys := make([]string, 0)

	//Переберем ключи мапы и добавим в нулевой слайс. append(slice []Type, elems ...Type) []Type
	for key := range collection {
		keys = append(keys, key)
	}

	//Осуществим сортировку ключей с помощью функции Strings из пакета sort
	sort.Strings(keys)
	return keys
}

// Объявим функцию askAlice()
func askAlice(query string) {
	if query == "Сколько у меня друзей?" {
		count := len(Database)
		fmt.Println("У тебя", count, "друзей.")
		return
	}
	if query == "Кто все мои друзья?" {
		//Создадим переменную в виде путой строки
		friendsString := ""

		sortFriends := getSortedKeys4(Database)

		for _, key := range sortFriends {
			friendsString += key + " "
		}
		fmt.Println("Твои друзья:", friendsString)
		return
	}
	if query == "Где все мои друзья?" {
		cityStrings := ""

		sortFriends := getSortedKeys4(Database)
		for _, key := range sortFriends {
			cityStrings += Database[key] + " "
		}
		fmt.Println("Твои друзья в городах:", cityStrings)
		return
	}
}

// объявим функцию, которая проверяет вопросы
func checkQuery(guery string) string {
	elements := strings.Split(guery, ",")

	if elements[0] == "Алиса" {
		return "запрос к Алисе"
	} else {
		return "запрос к кому-то еще"
	}

}

func main() {
	fmt.Println("Привет, я Алиса!")
	askAlice("Сколько у меня друзей?")
	askAlice("Кто все мои друзья?")
	askAlice("Где все мои друзья?")

	//Составим вопросы в виде слайса
	queries := []string{
		"Алиса, сколько у меня друзей?",
		"Андрей, ну где ты был?",
		"Андрей, ну обними меня скорей!",
		"Алиса, кто все мои друзья?",
	}

	// переберем список вопросов в цикле:
	for _, q := range queries {
		// каждый из вопросов передадим аргументом в функцию checkQuery()
		result := checkQuery(q)
		// и для каждого вызова напечатайте вопрос, а через дефис — вердикт программы
		fmt.Println(q, "-", result)
	}
}
