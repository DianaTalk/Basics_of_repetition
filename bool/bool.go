package main

import "fmt"

func coord(x, y int) string {
	// впишите нужные условия
	if x > 0 && y > 0 {
		return "Первая четверть"
	}
	if x < 0 && y > 0 {
		return "Вторая четверть"
	}
	if x < 0 && y < 0 {
		return "Третья четверть"
	}
	if x > 0 && y < 0 {
		return "Четвёртая четверть"
	}
	if y != 0 && x == 0 {
		return "Ось ординат"
	}
	if y == 0 && x != 0 {
		return "Ось абсцисс"
	}
	return "Точка (0,0)"
}

func main() {
	status := true

	//меняем статус на противоположное значение
	if status {
		status = false
	} else {
		status = true
	}
	fmt.Println(status)

	status1 := true
	//то же более короткой записью
	status1 = !status1
	fmt.Println(status1)

	numbers := []int{2, -4, 5, 0, 16, 44, 0, -1, 32, 4, 0}
	for _, i := range numbers {
		if i > 0 {
			fmt.Println("Число положительное")
		} else if i < 0 {
			fmt.Println("Число отрицательное")
		} else {
			fmt.Println("Ноль")
		}
	}

	fmt.Println(coord(-2, 5))
	fmt.Println(coord(0, 5))
}
