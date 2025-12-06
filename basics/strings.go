package main

import (
	"fmt"
	"strings"
)

func main() {

	//Представим строку как слайс рун
	str1 := []rune("привет, 朋友!")

	for i := 0; i < len(str1); i++ {
		fmt.Printf("код: %d, символ: %s, количество байтов: %d\n", str1[i], string(str1[i]), len(string(str1[i])))
	}

	monumentStr := "Я памятник себе воздвиг нерукотворный"
	//Переведем строку в слайс рун
	runeStr := []rune(monumentStr)
	//Соберем индексы определенных букв (их порядковые номера) в список
	indexSlice := []int{0, 1, 24, 25, 1, 2, 8, 6, 17, 24}
	//Пройдемся по списку в цикле и напечатаем буквы соответсвующие выбранным индексам
	for _, i := range indexSlice {
		fmt.Println(string(runeStr[i]))
	}

	str := "По Борнео и Ямайке ходит слон в трусах и майке"

	//используем функцию strings.Split, для разделения сроки на слова strings.Split(s string, sep string) []string
	newSlice := strings.Split(str, "")
	fmt.Println(newSlice)

	counterStr := "Раз-два-три-четыре-пять, вышел зайчик погулять"
	counterSlice := strings.Split(counterStr, "-")
	fmt.Println(counterSlice)

	wordsSlice := []string{"раз", "два", "три", "четыре", "пять", "вышел", "зайчик", "погулять"}

	//Используем функцию strings.Join, для соединения слайса в строку. strings.Join(elems []string, sep string) string
	newString := strings.Join(wordsSlice, "-")
	fmt.Println(newString)

	message := "У меня опять всё сломалось и не работает соединение с интернетом!"

	words := strings.Split(message, " ")

	for _, word := range words {
		if word == "стоимость" {
			fmt.Println("Переслать письмо в отдел биллинга")
			return
		}
		if word == "сломалось" {
			fmt.Println("Переслать письмо в техподдержку")
			return
		}
	}

}
