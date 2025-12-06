package main

import (
	"fmt"
	"time"
)

var database = map[string]string{
	"Серёга": "Омск",
	"Соня":   "Москва",
	"Дима":   "Челябинск",
	"Алина":  "Красноярск",
	"Егор":   "Пермь",
}

var offsetUTC1 = map[string]int{
	"Санкт-Петербург": 3,
	"Москва":          3,
	"Самара":          4,
	"Новосибирск":     7,
	"Екатеринбург":    5,
	"Нижний Новгород": 3,
	"Казань":          3,
	"Челябинск":       5,
	"Омск":            6,
	"Ростов-на-Дону":  3,
	"Уфа":             5,
	"Красноярск":      7,
	"Пермь":           5,
	"Воронеж":         3,
	"Волгоград":       3,
	"Краснодар":       3,
	"Калининград":     2,
}

func whatTime1(friend string) string {
	//Объявим функцию utc соответсвующую настоящему времени в соответствии с UTC
	utc := time.Now().UTC()
	//присвоим функции city значение имени друга, если он был найден в мапе database
	city, found := database[friend]
	if !found {
		return fmt.Sprintf("У тебя нет друга по имени %s \n", friend)
	}
	//вычислим время в городе друга с помощью метода Add. func (t time.Time) Add(d time.Duration) time.Time
	timefriend := utc.Add(time.Duration(offsetUTC1[city]) * time.Hour)
	return fmt.Sprintf("У твоего друга сейчас %s\n", timefriend.Format("15:04"))

}

func main() {
	arrivalTime := time.Date(2023, 7, 10, 19, 45, 0, 0, time.UTC)
	//Напишем фремя прибытия с помощью метода Format. func (t time.Time) Format(layout string) string
	fmt.Println("Самолет прибывает в", arrivalTime.Format("15:04"))

	now := time.Now()
	fmt.Println("Сейчас", now.Format("02.01.2006 15:04:05"))

	fmt.Println(whatTime1("Соня"))
}
