package main

import (
	"fmt"
	"sort"
	"strings"
)

// Объявляем мапу database
var database = map[string]string{
	"Серёга": "Омск",
	"Соня":   "Москва",
	"Миша":   "Оренбург",
	"Дима":   "Челябинск",
	"Алина":  "Красноярск",
	"Егор":   "Пермь",
	"Коля":   "Екатеринбург",
}

// Объявим функцию formatFriendsCount(), которая будет склонять существительные в зависимости от числительного в вопросе
func formatFriendsCount(friendsCount int) string {
	if friendsCount == 0 {
		return "нет друзей"
	}
	if friendsCount == 1 {
		return "1 друг"
	}
	if friendsCount >= 2 || friendsCount <= 4 {
		return fmt.Sprintf("%d друга", friendsCount)
	}
	return fmt.Sprintf("%d друзей", friendsCount)
}

// Объявим функцию, которая будет определять, кому пользователь задал вопрос
func processQuery(query string) string {
	splitName := strings.Split(query, ", ")
	if splitName[0] == "Алиса" {
		return processAlice(splitName[1])
	} else {
		return processFriend(splitName[0], splitName[1])
	}
	return ""

}

// Объявим функцию, которая будет отвечать на вопросы заданные Алисе
func processAlice(query string) string {
	if query == "сколько у меня друзей?" {
		friendsCount := len(database)
		return fmt.Sprintf("У тебя %s", formatFriendsCount(friendsCount))
	}
	if query == "кто все мои друзья?" {
		var friendsNames []string
		for name, _ := range database {
			friendsNames = append(friendsNames, name)
		}
		sort.Strings(friendsNames)
		return fmt.Sprintf("Твои друзья: %s", strings.Join(friendsNames, ", "))
	}
	if query == "где все мои друзья?" {
		uniqueCities := map[string]int{}
		for _, sities := range database {
			uniqueCities[sities] = 1
		}

		var friendsCity []string
		for city := range uniqueCities {
			friendsCity = append(friendsCity, city)
		}
		sort.Strings(friendsCity)
		return fmt.Sprintf("Твои друзья в городах: %s", strings.Join(friendsCity, ", "))
	}
	return "неизвестный запрос"
}

// Объявим функцию, которая будет отвечать на вопросы заданные друзьям
func processFriend(name, query string) string {
	city, isCity := database[name]

	if isCity {
		if query == "ты где?" {
			return fmt.Sprintf("%s в городе: %s", name, city)
		}
		return "неизвестный запрос"
	}
	return fmt.Sprintf("У тебя нет друга по имени %s", name)

}

func main() {
	fmt.Println("Привет, я Алиса!")
	fmt.Println(processQuery("Алиса, сколько у меня друзей?"))
	fmt.Println(processQuery("Алиса, кто все мои друзья?"))
	fmt.Println(processQuery("Алиса, где все мои друзья?"))
	fmt.Println(processQuery("Алиса, кто виноват?"))
	fmt.Println(processQuery("Соня, ты где?"))
	fmt.Println(processQuery("Коля, что делать?"))
	fmt.Println(processQuery("Антон, ты где?"))
}
