package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {

	//осуществим запрос погоды с помощью метода .Get из пакета net/http
	//ответ запишем в respons, err -возможная ошибка получения данных
	response, err := http.Get("https://bba4h86i8icpvi5ot97n.containers.yandexcloud.net/go/weather?0")
	if err != nil {
		fmt.Println(err)
		return
	}

	//запишем тело ответа в переменную body, err - возможная ошибка чтения ответа
	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println(err)
		return
	}
	//преобразуем http ответ из последовательности байтов в строку
	content := string(body)
	fmt.Println(content)

}
