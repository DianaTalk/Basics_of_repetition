package main

import "fmt"

func main() {
	//Объявим мапу, которая переводит слова на английский по запросу
	english := map[string]string{
		"рука":               "hand",
		"нога":               "leg",
		"хвост":              "tail",
		"суслик":             "gopher",
		"бэкенд-разработчик": "back-end developer",
	}

	fmt.Println(english["рука"])
	//Заменим значение ключа "Рука"
	english["рука"] = "arm"
	fmt.Println(english["рука"])
	//Создадим новую пару ключ-значение
	english["голова"] = "head"

	//Объявим мапу, которая хранит в себе города, где живут друзья
	friends := map[string]string{
		"Серёга": "Омск",
		"Соня":   "Москва",
		"Дима":   "Челябинск",
		"Айгуль": "Казань",
		"Алёна":  "Белгород",
		"Антон":  "Екатеринбург",
		"Костя":  "Петурбург",
	}

	fmt.Println(friends["Серёга"])
	friends["Серёга"] = "Оренбург"
	fmt.Println("Серёга переехал в славный город " + friends["Серёга"])
	fmt.Println(friends)
	friends["Даниил"] = "Санкт-Петербург"
	fmt.Println(friends)

	//Переберем мапу с помощью конструкции for/range
	for name, city := range friends {
		fmt.Printf("Наш друг %s живет в городе %s \n", name, city)
	}

	//Объявим два слайса для последующего объединения в мапу
	friendsNames := []string{"Аня", "Коля", "Лёша", "Лена", "Миша"}
	friendsCities := []string{"Владивосток", "Красноярск", "Москва", "Обнинск", "Чебоксары"}

	friend := map[string]string{}

	for idx, names := range friendsNames {
		cities := friendsCities[idx]
		friend[names] = cities

	}
	fmt.Println("Лена живёт в городе:", friend["Лена"])
}
