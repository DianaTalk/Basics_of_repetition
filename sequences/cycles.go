package main

import (
	"fmt"
)

// объявим функцию, которая будет находить бесконечный цикл
func detectLoop(list []int) bool {
	var (
		index   int
		counter int
	)

	for index >= 0 && index < len(list) {
		index = list[index]
		counter++
		if counter > len(list) {
			return true
		}
	}
	return false

}

func main() {
	muvies := map[string]float64{
		"Джони Мнемоник": 6.8,
		"Матрица":        8.5,
		"Сеть":           7.1,
		"Хакеры":         7.1,
	}
	sum := 0.0
	//с помощью цикла получим сумму рейтингов
	for _, raiting := range muvies {
		sum += raiting
	}
	fmt.Println("средняя оценка фильмов:", sum/float64(len(muvies)))

	muvie := "Матрица"
	//разобьем слово на симводы с использованием цикла
	for _, symbol := range muvie {
		fmt.Printf("| %c |\n", symbol)
		fmt.Printf("-----\n")
	}

	recommendedMovies := []string{"Хатико", "23", "Достучаться до небес",
		"Хакеры", "Трон", "1408"}

	hackersMovies := []string{"Трон", "Военные игры", "Тихушники",
		"Джонни Мнемоник", "Хакеры", "Нирвана",
		"23", "Враг государства", "Взлом",
		"Пароль рыба-меч", "Сеть", "Кто я"}
	//используем вложенный цикл, чтобы выявить совпадения в двух списках
	for _, rec := range recommendedMovies {
		for _, hack := range hackersMovies {
			if rec == hack {
				fmt.Printf("Разработчикам рекомендуем посмотреть фильм %q\n", rec)
			}
		}
	}

	list := []int{1, 5, 4, 8, 7, 6, 2, 3}
	var index int
	for index >= 0 && index < len(list) {
		fmt.Println(index)
		index = list[index]
	}

	list1 := []int{1, 5, 4, 8, 7, 6, 2, 3}
	loop := []int{1, 5, 4, 8, 7, 1, 2, 3, 9}
	fmt.Println("list имеет петлю?", detectLoop(list1))
	fmt.Println("loop имеет петлю?", detectLoop(loop))

	var counter int
	//с помощью цикла найдем количество чисел меньше 1000 которые делятся на 3
	for i := 0; i <= 1000; i++ {
		if i%3 == 0 {
			counter++
		}
	}
	fmt.Println(counter)

	list2 := []string{"фазан", "сидит", "где", "знать", "желает", "охотник", "Каждый"}
	//переберем слайс в обратном порядке
	for i := len(list2) - 1; i >= 0; i-- {
		fmt.Println(list2[i])
	}

	var n int

	//для остановки цикла сипользуетя ключевое слово break
	for {
		if n > 5 {
			break
		}
		n++
	}
	fmt.Println(n)

	//для ключевых слов break и contine(используется для пропуска) при необходимости можно использовать метку
top:
	for k := 0; k <= 10; k++ {
		for j := 0; j < k; j++ {
			if k*j > 50 {
				fmt.Println(k, j)
				break top
			}
		}
	}

}
