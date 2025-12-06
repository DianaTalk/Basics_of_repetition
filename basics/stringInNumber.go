package main

import (
	"fmt"
	"strconv"
)

func main() {
	linesToday := "50"
	linesYesterday := "100.5"

	//Преобразуем переменную linesToday из типа string в тип int, используя функцию Atoi() из пакета strconv. strconv.Atoi(s string) (int, error)
	//Учтем, что если функция не сможет преобразовать sting в int, программа завершится ошибкой
	today, err := strconv.Atoi(linesToday)
	if err != nil {
		panic(err)
	}

	//Преобразуем переменную linesYesterday из типа string в тип float64, используюя функцию ParseFloat() из пакета strconv. strconv.ParseFloat(s string, bitSize int) (float64, error)
	//Учтем, что если функция не сможет преобразовать sting в float64, программа завершится ошибкой
	yesterday, err := strconv.ParseFloat(linesYesterday, 64)
	if err != nil {
		panic(err)
	}

	//Вычислим переменную lines путем сложения переменных today и yesterday и выведем значение в терминал
	//Учтем, что для сложения необходимо привести переменные к одному типу, в данном случае к float64
	lines := float64(today) + yesterday

	fmt.Println(lines)

	//Объявим и инициализируем переменную count типа int, предобразуем тип в строку с помощью функции Itoa из пакета strconv и выведем сообщение в терминал. strconv.Itoa(i int) string
	count := 8
	fmt.Println("У вас " + strconv.Itoa(count) + " новых сообщений.")

}
