package main

import (
	"fmt"
	"strings"
)

func main() {
	quote1 := "Работает? Не трогай"
	quote2 := "Если твой код работает, значит, это хороший код"
	quote3 := "Лень — главное достоинство программиста"

	fmt.Println(antepenultWord(quote1))
	fmt.Println(antepenultWord(quote2))
	fmt.Println(antepenultWord(quote3))
}

// Функция antepenultWord принимает на вход строку и возвращает третье с конца слово
func antepenultWord(msg string) string {
	//Разобьем стоку на слайс с помощью функции strings.Split (s string, sep string) []string
	msgSlice := strings.Split(msg, " ")

	if len(msgSlice) < 3 {
		return "Строка содержит меньше трёх слов"
	}
	return msgSlice[len(msgSlice)-3]

}
