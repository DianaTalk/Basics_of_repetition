package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func main() {
	//объявим переменную с URL для обращения
	baseURL := "https://bba4h86i8icpvi5ot97n.containers.yandexcloud.net/go/weather"

	//создадим объект, в котором будут храниться параметры с помощью Values из пакета url. type Values map[string][]string
	params := url.Values{}

	//Зададим имена и значения параметров. func (v url.Values) Add (key string, value string)
	params.Add("0", "")
	params.Add("T", "")
	params.Add("M", "")
	params.Add("lang", "ru")

	//преобразуем ранее определенную URL-строку в URL-объект. func url.Parse (rawURL string) (*url.URL, error)
	urlInstance, err := url.Parse(baseURL)
	if err != nil {
		fmt.Println(err)
		return
	}

	//задаем параметры запроса. func (v url.Values) Encode() string
	urlInstance.RawQuery = params.Encode()

	//выполняем запрос и обрабатываем ответ. func http.Get (url string) (resp *http.Response, err error)
	response, err := http.Get(urlInstance.String())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(response.Status)

	//получаем тело ответа в переменную body. func io.ReadAll (r io.Reader) ([]byte, error)
	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println(err)
		return
	}

	//переведем ответ из последовательности байтов в строку
	content := string(body)
	fmt.Println(content)

}
