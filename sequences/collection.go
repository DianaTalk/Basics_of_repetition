package main

import "fmt"

func sliceFunc(collection []int) {
	collection[1] = 33
}

func arrayFunc(collection [8]int) {
	collection[1] = 15

}

func main() {
	//объявим массив без элементов
	var massive [5]int
	fmt.Println(massive)

	//объявим массив с элементами
	numbers := [3]int{5, 3, 9}
	fmt.Println(numbers)

	//объявим массив с элементами, где длинна массива определяется автоматически
	auto := [...]int{4, 8, 6, -1, 4, 7}
	len := len(auto)
	fmt.Println(auto, len)

	slice := []int{8, 7, 6, 5, 4, 3, 2, 1}
	array := [8]int{8, 7, 6, 5, 4, 3, 2, 1}

	//в слайсе хранятся не сами элементы, а ссылка на них, потому при изменении слайса в функции, изменится и сам слайс
	sliceFunc(slice)
	arrayFunc(array)
	fmt.Println(slice, array)

	slice1 := []int{1, 2, 3, 4, 5}

	//добавим в слайс элементы
	slice1 = append(slice1, 6)
	fmt.Println("Напечатаем новый слайс:", slice1)
	fmt.Println("Можно использовать добавление сразу:", append(slice1, 17))

	//строку можно представить как слайс символов типа rune
	muvie := []rune("Джонни Мнемоник")
	fmt.Printf("%c", muvie[0])
	fmt.Printf("%c", muvie[2])
	fmt.Printf("%c", muvie[7])
	fmt.Printf("%c", muvie[13])
	fmt.Printf("%c", muvie[14])

}
