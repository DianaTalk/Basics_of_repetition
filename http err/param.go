package main

import (
	"fmt"
	"net/http"
	"net/url"
)

func main() {

	//определяем URL для обращения
	baseURL := "https://yandex.ru/search/"

	//создаем объект в котором будут храниться параметры с помощью Values из пакета url. type Values map[string][]string
	param := url.Values{}

	//заполняем параметры URL как пару из ключа и значения. func (v url.Values) Add(key string, value string)
	param.Add("text", "что такое backend")
	param.Add("lr", "213")

	//преобразовываем ранее определенную URL строку в URL объект. func url.Parse(rawURL string) (*url.URL, error)
	urlInstance, err := url.Parse(baseURL)
	if err != nil {
		fmt.Println(err)
		return
	}

	//задаем параметры запроса func (v url.Values) Encode() string
	urlInstance.RawQuery = param.Encode()

	//преобразуем полученный URL с параметрами в строку. func (u *url.URL) String() string
	formattedURL := urlInstance.String()
	fmt.Println(formattedURL)

	//выполняем запрос URL с полученными параметрами и получаем ответ. func http.Get(url string) (resp *http.Response, err error)
	response, err := http.Get(formattedURL)
	if err != nil {
		fmt.Println(err)
		return
	}
	//получим статус запроса
	fmt.Println(response.Status)
}
