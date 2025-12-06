package main

import (
	"fmt"
	"strconv"
)

func main() {
	user := "молодой падаван"
	lines := 50
	//Преобразуем значение lines в строку с помощью функции Itoa из пакета strconv и выводим на экран. strconv.Itoa(i int) string
	fmt.Println("Поздравляю,", user, ". Ты написал", strconv.Itoa(lines), "строчек кода.")
}
