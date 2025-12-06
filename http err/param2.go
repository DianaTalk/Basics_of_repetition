package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func main() {
	//определяем URL для обращения и его параметры. type Values map[string][]string
	baseURL := "https://wttr.in/"
	params := url.Values{}

	//для параметров задаются только их имена, значения остаются пустыми. func (v url.Values) Add (key string, value string)
	params.Add("u", "")
	params.Add("T", "")

	//преобразуем URL строку в объект и заполняем параметры. func url.Parse (rawURL string) (*url.URL, error)
	urlInstance, err := url.Parse(baseURL)
	if err != nil {
		fmt.Println(err)
		return
	}

	//задаем параметры запроса. func (v url.Values) Encode() string
	urlInstance.RawQuery = params.Encode()

	//выполняем запрос и обрабатываем ответ. func http.Get (url string) (resp *http.Response, err error). func (u *url.URL) String() string
	response, err := http.Get(urlInstance.String())
	if err != nil {
		fmt.Println(err)
		return
	}
	//получаем статус запроса
	fmt.Println(response.Status)

	//запишем тело ответа в переменную body. func io.ReadAll(r io.Reader) ([]byte, error)
	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println(err)
		return
	}

	//переведем ответ из последовательности байтов в строку
	content := string(body)
	fmt.Println(content)

}
