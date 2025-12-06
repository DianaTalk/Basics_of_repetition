package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {

	//Из пакета net/http вызывается метод .Get. func http.Get(url string) (resp *http.Response, err error)
	//http-ответ быдет записан в response, в err будет записана возможная ошибка
	response, err := http.Get("http://info.cern.ch")
	//ключевое слово nil означает отсутствие ошибки
	if err != nil {
		fmt.Println(err)
		return
	}

	//из пакета io вызывается метод .ReadAll для чтения http-ответа. func io.ReadAll (r io.Reader) ([]byte, error)
	//тело http-ответа будет записано в переменную body, в err - возможная ошибка чтения
	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println(err)
		return
	}
	//преобразуем тело http ответа из последовательности байтов в строку и выводим на печать
	content := string(body)
	fmt.Println(content)
}
