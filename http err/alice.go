package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// объявим распространенные ошибки вне функции
var (
	ErrUndefinedQuestion     = errors.New("неизвестный вопрос")
	ErrInvalidQuestionFormat = errors.New("неизвестный формат вопроса")
)

// объявим необходимые для работы мапы
var (
	Database = map[string]string{
		"Алексей": "Калининград",
		"Алина":   "Красноярск",
		"Артём":   "Владивосток",
		"Дима":    "Челябинск",
		"Егор":    "Пермь",
		"Коля":    "Красноярск",
		"Миша":    "Москва",
		"Петя":    "Михайловка",
		"Сергей":  "Омск",
		"Соня":    "Москва",
	}

	UTCOffSet = map[string]int{
		"Владивосток":     10,
		"Волгоград":       3,
		"Воронеж":         3,
		"Екатеринбург":    5,
		"Казань":          3,
		"Калининград":     2,
		"Краснодар":       3,
		"Красноярск":      7,
		"Москва":          3,
		"Нижний Новгород": 3,
		"Новосибирск":     7,
		"Омск":            6,
		"Пермь":           5,
		"Ростов-на-Дону":  3,
		"Самара":          4,
		"Санкт-Петербург": 3,
		"Уфа":             5,
		"Челябинск":       5,
	}
)

// объявим функцию для сортировки имен друзей
func getSortFriends(collection map[string]string) []string {
	//создадим нулевой слайс с помощью функции make. make(t Type, size ...int) Type
	names := make([]string, 0, len(Database))
	for friends, _ := range collection {
		//добавляем значения в слайс с помощью функции append. append(slice []Type, elems ...Type) []slice
		names = append(names, friends)
	}
	sort.Strings(names)
	return names
}

func getSortCities(collection map[string]string) []string {
	//объявим нулевой слайс с помощью функции make. make (slice Type, size ...int) []Type
	cities := make([]string, 0, len(Database))
	for _, city := range collection {
		//внесем в нулевой слайс города друзей. append(slice []Type, elems ...type) []Type
		cities = append(cities, city)
	}
	sort.Strings(cities)
	return cities
}

// объявим функцию для форматирования количества друзей
func formatFriendsCount(count int) string {
	if count == 0 {
		return "нет друзей"
	} else if count == 1 {
		return "один друг"
	} else if count >= 2 && count <= 4 {
		return fmt.Sprintf("%d друга", count)
	}
	return fmt.Sprintf("%d друзей", count)
}

func timeFriends(city string) string {
	//получим время сдвига города из мапы UTCOffSet
	offsetCity := UTCOffSet[city]
	//получим настоящее время по UTC. func time.Now() time.Time  func (t time.Time) UTC() time.Time
	UTCTime := time.Now().UTC()
	//Добавим к настоящему времени время сдвига. func (t time.Time) Add(d time.Duration) time.Time
	timeFriend := UTCTime.Add(time.Duration(offsetCity) * time.Hour)
	//приведем время к формату 15:04
	return timeFriend.Format("15:04")
}

func weatherFriends(city string) (string, error) {
	//определяем URL для обращения
	baseURL := "https://bba4h86i8icpvi5ot97n.containers.yandexcloud.net/go/weather"
	//создаем объект в котором будут хранится параметры с помощью Values из пакета url. type Values map[string]string
	params := url.Values{}
	//заполняем параметры как пары ключ:значение. func (v url.Values) Add(key string, values string)
	params.Add("0", "")
	params.Add("M", "")
	params.Add(city, "")
	//преобразовываем ранее определенную URL строку в URL объект. func url.Parse(rowURL string) (*url.URL, error)
	urlInstance, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("сетевая ошибка: %v", err)
	}
	//задаем параметры запроса. func (v url.Values) Encode string
	urlInstance.RawQuery = params.Encode()
	//выполняем запрос URL и получаем ответ. func http.Get (url string) (resp *http.Response, err error). func (u *url.URL) String() string
	response, err := (http.Get(urlInstance.String()))
	if err != nil {
		return "", fmt.Errorf("сетевая ошибка: %v", err)
	}
	//Запишем тело ответа в переменную body. func io.ReadAll(r io.Reader) ([]byte, error)
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", fmt.Errorf("ошибка на сервере погоды: %v", err)
	}
	//переведем ответ из последовательности байтов в строку
	content := string(body)
	return content, nil
}

// объявим функцию для разбора вопросов и направления их к адресату
func askQuestions(question string) (string, error) {
	//для разделения адресата и вопроса используем функцию Split из пакета strings. strings.Split(s string, sep string) []string
	slice := strings.Split(question, ", ")
	if len(slice) != 2 {
		return question, ErrInvalidQuestionFormat
	} else if slice[0] == "Алиса" {
		return askAlice(slice[1])
	}
	return askFriend(slice[0], slice[1])

}

// Объявим функцию которая будет отвечать на вопросы адресованные Алисе
func askAlice(question string) (string, error) {
	//для получения ответов на вопросы используем конструкцию switch
	switch question {
	case "сколько у меня друзей?":
		friendsCount := len(Database)
		answerCount := formatFriendsCount(friendsCount)
		return fmt.Sprintf("У тебя %s", answerCount), nil
	case "кто все мои друзья?":
		sortName := getSortFriends(Database)
		//объединим имена из слайса с помощью функции Join. strings.Join(slice []Type, sep string) string
		friendsName := strings.Join(sortName, ", ")
		return friendsName, nil
	case "где все мои друзья?":
		sortCities := getSortCities(Database)
		citiesFriend := strings.Join(sortCities, ", ")
		return citiesFriend, nil
	default:
		return "", ErrUndefinedQuestion
	}
}

func askFriend(friendName, question string) (string, error) {
	friendCity, exist := Database[friendName]
	if !exist {
		return "", fmt.Errorf("У тебя нет друга по имени %s", friendName)
	}
	if question == "ты где?" {
		return fmt.Sprintf("%s в городе %s", friendName, friendCity), nil
	}
	if question == "который час?" {
		_, exist := UTCOffSet[friendCity]
		if !exist {
			return "", fmt.Errorf("Не могу определить время в городе %s", friendCity)
		}
		timeFriend := timeFriends(friendCity)
		return fmt.Sprintf("У твоего друга %s сейчас %s", friendName, timeFriend), nil
	}
	if question == "как погода?" {
		return weatherFriends(friendCity)
	}
	return "", ErrInvalidQuestionFormat
}

func main() {

	//объявим слайс списка вопросов
	questions := []string{
		"Алексей, который час?",
		"Алиса, где все мои друзья?",
		"Алиса, кто виноват?",
		"Алиса, кто все мои друзья?",
		"Алиса, сколько у меня друзей?",
		"Антон, как погода?",
		"Антон, который час?",
		"Антон, ты где?",
		"Артём, который час?",
		"Коля, как погода?",
		"Коля, ты где?",
		"Петя, который час?",
		"Соня, как погода?",
		"Соня, что делать?",
	}

	//переберем слайс с помощью цикла for/range
	for _, question := range questions {
		answer, err := askQuestions(question)
		if err != nil {
			fmt.Println(question, "-", err)
			continue
		}
		fmt.Println(question, "-", answer)
	}
}
