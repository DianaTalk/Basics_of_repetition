package main

import (
	"fmt"
	"time"
)

func whatTime(friend string) time.Time {

	var database = map[string]string{
		"Серёга": "Омск",
		"Соня":   "Москва",
		"Дима":   "Челябинск",
		"Алина":  "Красноярск",
		"Егор":   "Пермь",
	}

	var offsetUTC = map[string]int{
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
	//напишем функцию настоящему времени в соответствии с UTC
	utc := time.Now().UTC()
	//В функцию city примем город, в случае, если друг будет найден в мапе(found==true), иначе вернум UTC
	city, found := database[friend]
	if !found {
		return utc
	}
	//Вернум значение времени в городе найденного друга, используя метод Add. func (t time.Time) Add(d time.Duration) time.Time
	return utc.Add(time.Duration(offsetUTC[city]) * time.Hour)

}

func main() {
	var t time.Time
	fmt.Println(t)

	now := time.Now()
	fmt.Println("Сейчас", now)
	start := time.Date(1961, 4, 12, 6, 7, 0, 0, time.UTC)
	landing := time.Date(1961, 4, 12, 7, 55, 0, 0, time.UTC)

	//вычислим разницу во времени с помощью метода Sub. func (t time.Time) Sub(u time.Time) time.Duration
	duration := landing.Sub(start)
	fmt.Println(duration)
	fmt.Printf("Полет Гагарина проходил %d минут\n", int(duration.Minutes()))

	begin := time.Date(2011, 4, 17, 0, 0, 0, 0, time.UTC)
	end := time.Date(2019, 4, 15, 0, 0, 0, 0, time.UTC)

	duration1 := end.Sub(begin)
	fmt.Printf("Сериал шел %d дней\n", int(duration1.Hours()/24))

	v120 := time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC)
	v121 := time.Date(2023, 8, 8, 0, 0, 0, 0, time.UTC)

	duration3 := v121.Sub(v120)
	days := int(duration3.Hours() / 24)
	fmt.Printf("Между выходами версий прошло %d дней\n", days)

	//Вычислим московское время от UTC c помощью метода Add. func (t time.Time) Add(d time.Duration) time.Time
	utc := time.Now().UTC()
	msk := utc.Add(3 * time.Hour)
	fmt.Println("В Москве сейчас:", msk)

	//Вычислим разницу в промежутках времени с помощью функции time.Duration
	timeBottas := time.Duration(1*time.Minute + 25*time.Second + 580*time.Millisecond)
	timeHamilton := timeBottas + time.Duration(477*time.Millisecond)
	fmt.Println("Время самого быстрого круга Хэмилтона:", timeHamilton)

	ti := whatTime("Соня")
	fmt.Printf("У Сони %d ч.\n", ti.Hour())
}
