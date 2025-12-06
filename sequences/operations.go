package main

import (
	"fmt"
	"strings"
)

func main() {
	slice := []int{789, 0, -45, 123, -77, 1029, 56, 39}
	var imax int //индекс максимального значения
	var imin int //индекс минимального значения
	//переберем элементы слайса в цикле. изначально программа считает, что максимальное значение находится в slice[0] = 789, после чего сравнивает все элементы и выбирает максимальное значение
	for i, v := range slice {
		if v > slice[imax] {
			imax = i
		}
		if v < slice[imin] {
			imin = i
		}
	}
	fmt.Println("индекс максимального значения равен:", imax)
	fmt.Println("индекс минимального значения равен:", imin)

	baggage := []string{"Диван", "Чемодан", "Саквояж", "Картина"}
	addBaggage := []string{"Корзина", "Картонка", "Маленькая собачонка"}
	//объединим два слайса в один (конкатенация). func append(slice []Type, elems ...Type) []Type
	fullbaggage := append(baggage, addBaggage...)
	fmt.Println(fullbaggage)

	numbers := [5]int{1, 2, 3, 4, 5}
	//сделаем срезы
	slice1 := numbers[1:4]
	slice2 := numbers[1:len(slice1)]
	//элементы слайса являются ссылкой на элементы массива, в связи с чем изменения произойдут во всех трех последовательностях
	slice2[0] = 7
	fmt.Println(numbers, slice1, slice2)

	//срезы можно создавать сокращенной записью [:3], [3:]
	slice3 := numbers[:3]
	//слайсы можно создавать с помощью функции make. func make(t Type, size ...int) Type
	slice4 := make([]int, 3)
	//создадим слайс путем объединения двух слайсов
	slice5 := append(slice3, slice4...)
	fmt.Println(slice3, slice4, slice5)

	//составим слова в нужном порядке с помощью нового слайса
	words := []string{"Терры", "важны", "в", "Роботы", "стали", "период", "эмиграции", "c"}

	//создадим нулевой файл емкостью как и слайс words. func cap (v Type) int
	newSlice := make([]string, 0, cap(words))
	//добавим в нулевой слайс слова с помощью индексов. func append(slice []Type, elems ...Type) []Type
	newSlice = append(newSlice, words[3], words[4], words[1], words[2], words[5], words[6], words[7], words[0])
	fmt.Println(strings.Join(newSlice, " "))

	//второй способ создания нового слайса с помощью срезов
	newSlice1 := make([]string, 0, cap(words))
	newSlice1 = append(newSlice1, words[3:5]...)
	newSlice1 = append(newSlice1, words[1:3]...)
	newSlice1 = append(newSlice1, words[5:]...)
	newSlice1 = append(newSlice1, words[0])
	fmt.Println(strings.Join(newSlice1, " "))

}
