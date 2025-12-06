package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {

	//передадим строкой URL сайта harb. func http.NewRequest (method string, url string, body io.Reader) (*http.Request, error)
	request, err := http.NewRequest("GET", "https://habr.com/", nil)
	if err != nil {
		fmt.Println(err)
		return
	}

	//запросим материалы на русском языке. func (h http.Header) Add(key string, value string)
	request.Header.Add("Accept-Language", "ru")

	//создадим http-клиент, который будет выполнять запрос
	client := &http.Client{}

	//выполним ранее созданный запрос с указанным адресом и методом. func (c *http.Client) Do(req *http.Request) (*http.Response, error)
	response, err := client.Do(request)

	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(response.Status)

	//запишем тело запроса в переменную body. func io.ReadAll(r io.Reader) ([]byte, error)
	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println(err)
		return
	}

	// объявим и инициализируем переменную куда передадим тело запроса в виде последовательности байт преобразованных в строку
	content := string(body)
	fmt.Println(content)

}
