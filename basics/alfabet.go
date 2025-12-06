package main

import "fmt"

func main() {
	//Объявим функцию слайс типа string
	russianAlfabet := []string{}
	var ch rune
	//наполним слайс алфавитом с помощью перебора букцв в функции ch. append(slice []Type, elems ...Type) []Type
	for ch = 'а'; ch >= 'я'; ch++ {
		russianAlfabet = append(russianAlfabet, string(ch))
	}

	fmt.Printf("%s - последняя буква алфавита", russianAlfabet[len(russianAlfabet)-1])

}
