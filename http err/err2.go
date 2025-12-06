package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func whatWeather(city string) (string, error) {

	//объявим функцию, которая будет содержать URL для последующего обращения
	baseURL := "https://bba4h86i8icpvi5ot97n.containers.yandexcloud.net/go/weather"

	//создадим функцию для хранения параметров. type Values map[string][]string
	params := url.Values{}

	//Добавим параметры. func (v url.Values) Add(key string, value string)
	params.Add("0", "")
	params.Add("M", "")
	params.Add("city", city)

	//Преобразуем ранее определенную URL-строку в URL-объект. func url.Parse (rawURL string) (*url.URL, error)
	urlInstance, err := url.Parse(baseURL)
	if err != nil {
		return "ошибка преобразования URL:", err
	}

	//Применим в URL объект выбранные параметры. func (v url.Values) Encode() string
	urlInstance.RawQuery = params.Encode()

	//Выполним запрос и обработаем ответ. func http.Get(url string) ([]byte, error). func (u *url.URL) String() string
	response, err := http.Get(urlInstance.String())
	if err != nil {
		return "сетевая ошибка:", err
	}

	//Запишем тело ответа в переменную body
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "ошибка на сервере погоды:", err
	}

	//преобразуем последовательность байтов в строку
	content := string(body)

	return content, nil

}

func main() {
	cities := []string{
		"Омск",
		"Калининград",
		"Челябинск",
		"Владивосток",
		"Красноярск",
		"Москва",
		"Екатеринбург",
	}

	fmt.Println("Погода в городах:")
	for _, city := range cities {
		cityWeather, err := whatWeather(city)
		if err != nil {
			fmt.Println(city, err)
			return
		}
		fmt.Println(city, cityWeather)

	}
}
