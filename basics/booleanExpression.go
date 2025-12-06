package main

import "fmt"

func main() {
	b := false
	fmt.Println(!b)
	fmt.Println(b)
	b = !b
	fmt.Println(b)

	fmt.Println(!(5 < 2))
	fmt.Println((5 > 2))

	//С помощью логиечского выражения осуществим проверку выражения
	wind := false

	if !wind {
		fmt.Println("Ночь тиха")
	} else {
		fmt.Println("Поднялся ветер")
		fmt.Println("Серые тучи развеял")
		fmt.Println("Новые тянутся с юга")
	}

	//Проверим приоритетность выполнения выражений с использованием логических операторов
	x := 44

	if !(x > 40) || x < 45 && x != 42 {
		fmt.Println("Выражение вернуло true!")
	} else {
		fmt.Println("Выражение вернуло false!")
	}

	//Программа, которая по совокупности данных определяет погоду и выводит на экран сообщение
	beaufort := 6
	isRaining := false
	temperature := 16
	//Для правильной работы выражения необходимо первую часть взять в скобки, так как логический оператор || возвращает true, если хотя бы одно из выражений возвращает true
	if (!isRaining || beaufort <= 4) && temperature > 22 {
		fmt.Println("Идем гулять, на улице хорошо")
	} else {
		fmt.Println("Сидим дома")
	}

	//напишем программу, которая, изходя из условий, посоветует, что мы можем использовать для завтрака
	milk := !true  // молоко
	flakes := true // хлопья
	// яйца могут быть двух видов: С0 и C1
	eggsC0 := false // яйца С0
	eggsC1 := false // яйца С1

	var breakfast string

	if eggsC0 || eggsC1 {
		if milk {
			breakfast = "- омлет"
		} else {
			breakfast = "яичница"
		}
	}

	if !eggsC0 && !eggsC1 {
		if milk && flakes {
			breakfast = "хлопья с молоком"
		} else if milk {
			breakfast = "стакан молока"
		} else if flakes {
			breakfast = "пожуем сухие хлопья"
		} else {
			breakfast = "ничего нет, разгрузочный день"
		}
	}

	fmt.Println("Сегодня на завтрак", breakfast)

}
