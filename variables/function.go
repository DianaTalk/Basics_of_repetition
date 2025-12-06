package main

import "fmt"

func maxInt(a, b int) int {
	if a < b {
		return b
	} else if a > b {
		return a
	}
	return a
}

func maxIntAny(numbers ...int) int {

	if len(numbers) == 0 {
		return 0
	}
	//объявим функцию со значением первого элемента
	maxNum := numbers[0]
	//переберем элементы с помощью цикла
	for i := 0; i < len(numbers); i++ {
		if numbers[i] > maxNum {
			maxNum = numbers[i]
		}
	}
	return maxNum
}

//объявим функцию с неопределенным количеством элементов
func printAllStrings(strs ...string) {
	//переберем агрументы
	for _, s := range strs {
		fmt.Println(s)
	}
}

func main() {
	max := maxInt(10, 11)
	fmt.Println(max)

	max1 := maxIntAny(10, 11, -4, 15, 0)
	// ещё проверяем работу функции при вызове без параметров
	fmt.Println(max1, maxIntAny())

	// вызов функции с тремя аргументами
	printAllStrings("Мир", "Дружба", "Жвачка")
	// вызов функции с одним аргументом
	printAllStrings("Одно слово")
	// вызов функции без аргументов — ничего не будет напечатано
	printAllStrings()
}
