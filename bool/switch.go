package main

import "fmt"

func achievement(grade int) string {
	switch grade {
	case 1:
		return "К сожалению, у вас возникли большие проблемы."
	case 2:
		return "Похоже, вы не готовились к экзамену."
	case 3:
		return "Вы способны на большее."
	case 4:
		return "Вам не хватило чуть-чуть до «Отлично»."
	case 5:
		return "Супер! Вы молодец!"
	default:
		return "Вообще-то, у нас пятибалльная система оценок."
	}
}

func printCounter(count int) {
	switch count {
	case 0:
		fmt.Print("0")
		fallthrough
	case 1:
		fmt.Print("1")
		fallthrough
	case 2:
		fmt.Print("2")
		fallthrough
	case 3:
		fmt.Print("3")

	}
	fmt.Println("")
}

func printWind(beaufort int) {
	var comment string
	switch beaufort {
	case 0:
		comment = "штиль"
	case 1, 2, 3:
		comment = "слабый ветер"
	case 4, 5:
		comment = "умеренный ветер"
	case 6, 7, 8:
		comment = "сильный ветер"
	case 9, 10, 11:
		comment = "шторм"
	case 12:
		comment = "ураган"
	}
	fmt.Println(beaufort, comment)

}

func main() {
	for i := 1; i <= 6; i++ {
		fmt.Println(achievement(i))
	}
	for i := 0; i < 4; i++ {
		printCounter(i)
	}
	for i := 0; i < 13; i++ {
		printWind(i)
	}

	month := []int{-1, 0, 1, 1, -1, -1, 0, 0, 0, -1, 1, 1, 1, 0, 0, 0,
		1, 1, -1, 0, -1, 1, 0, 0, 1, 1, -1, -1, 0, 0, 0}
	var sun, rain, clouds int

	for _, f := range month {
		switch f {
		case -1:
			rain++
		case 0:
			clouds++
		case 1:
			sun++
		}

	}

	fmt.Println("Ясно:", sun, "Облака:", clouds, "Дождь:", rain)
}
