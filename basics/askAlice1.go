package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

var database1 = map[string]string{
	"Сергей":  "Омск",
	"Соня":    "Москва",
	"Алексей": "Калининград",
	"Миша":    "Москва",
	"Дима":    "Челябинск",
	"Алина":   "Красноярск",
	"Егор":    "Пермь",
	"Коля":    "Красноярск",
	"Артём":   "Владивосток",
	"Петя":    "Михайловка",
}

var offsetUTC2 = map[string]int{
	"Москва":          3,
	"Санкт-Петербург": 3,
	"Новосибирск":     7,
	"Екатеринбург":    5,
	"Нижний Новгород": 3,
	"Казань":          3,
	"Челябинск":       5,
	"Омск":            6,
	"Самара":          4,
	"Ростов-на-Дону":  3,
	"Уфа":             5,
	"Красноярск":      7,
	"Воронеж":         3,
	"Пермь":           5,
	"Волгоград":       3,
	"Краснодар":       3,
	"Калининград":     2,
	"Владивосток":     10,
}

func whatTime2(city string) string {
	utcTime := time.Now().UTC()
	friendTime := utcTime.Add(time.Duration(offsetUTC2[city]) * time.Hour)
	return friendTime.Format("15:04")
}

func processQuery1(query string) string {
	split := strings.Split(query, ", ")
	if split[0] == "Алиса" {
		return processAlice1(split[1])
	}
	return processFriend1(split[0], split[1])
}

func getSortFriend(collection map[string]string) []string {
	slice := make([]string, 0)

	for name, _ := range collection {
		slice = append(slice, name)
	}
	sort.Strings(slice)
	return slice
}

func processAlice1(query string) string {
	if query == "сколько у меня друзей?" {
		countFriend := len(database1)
		if countFriend == 0 {
			return fmt.Sprintf("У тебя нет друзей")
		}
		if countFriend == 1 {
			return fmt.Sprintf("У тебя один друг")
		}
		if countFriend >= 2 && countFriend <= 4 {
			return fmt.Sprintf("У тебя %d друга", countFriend)
		}
		return fmt.Sprintf("У тебя %d друзей", countFriend)
	}

	if query == "кто все мои друзья?" {
		return fmt.Sprintf("Твои друзья: %s", getSortFriend(database1))
	}

	if query == "где все мои друзья?" {
		friendsName := getSortFriend(database1)
		cities := make([]string, 0)
		for _, name := range friendsName {
			cities = append(cities, database1[name])
		}
		result := strings.Join(cities, ", ")
		return result
	}
	return "неизвестный запрос"
}

func processFriend1(name, query string) string {
	city, found := database1[name]
	if !found {
		return fmt.Sprintf("У тебя нет друга %s", name)
	}
	if query == "ты где?" {
		return fmt.Sprintf("%s в городе %s", name, city)
	}
	if query == "который час?" {
		for offsetsity, _ := range offsetUTC2 {
			if offsetsity == city {
				return fmt.Sprintf("Там сейчас время: %s", whatTime2(offsetsity))
			}
			return fmt.Sprintf("Не могу определить время в городе: %s", offsetsity)
		}

	}
	return "неизвестный запрос"
}

func runner() {
	//Инициализируем слайс с вопросами к Алисе
	queries := []string{
		"Алиса, сколько у меня друзей?",
		"Алиса, кто все мои друзья?",
		"Алиса, где все мои друзья?",
		"Алиса, кто виноват?",
		"Коля, ты где?",
		"Соня, что делать?",
		"Антон, ты где?",
		"Алексей, который час?",
		"Артём, который час?",
		"Антон, который час?",
		"Петя, который час?",
	}
	for _, query := range queries {
		fmt.Println(query, "-", processQuery1(query))
	}
}

func main() {
	runner()
}
