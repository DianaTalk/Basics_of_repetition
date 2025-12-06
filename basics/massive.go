package main

import "fmt"

func main() {

	//объявим и инициализируем массив names длиной 3
	names := [3]string{"Васе", "Вите", "Мише"}
	getOut := "надо выйти"

	fmt.Println(names[0], getOut)
	fmt.Println(names[1], getOut)
	fmt.Println(names[2], getOut)

	//объявим и инициализируем слайс names1
	names1 := []string{"Васе", "Вите", "Мише"}

	fmt.Println(names1[0], getOut)
	fmt.Println(names1[1], getOut)
	fmt.Println(names1[2], getOut)

	//добавим в слайс names1 еще одно значение с помощью функции append(). append(slise []Type, elems ...Type) []Type
	names1 = append(names1, "Диме")
	fmt.Println(names1[3], getOut)

	//вычислим длину слайса names1 с помощью функции len(). len(v Type) int
	countMen := len(names1)
	fmt.Println(countMen, "мужчинам надо выйти")

	//Создадим слайс из массива names при помощи среза names2 и выведем в терминал значения
	names2 := names[0:2]
	//Учтем, что в срез будут входить значения с индексом 0 и 1, а последнее значение среза входить не будет
	fmt.Println(names2[0], "и", names2[1], "надо выйти")

}
