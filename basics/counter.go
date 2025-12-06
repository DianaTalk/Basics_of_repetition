package main

import "fmt"

//Объявим функцию roomsEqual() с параметрами roomSize и roomList
func roomsEqual(roomSize float64, roomList []float64) {
	count := 0
	for _, room := range roomList {
		if room == roomSize {
			count++
		}
	}
	fmt.Printf("Комнат площадью %.2f кв. м: %d\n", roomSize, count)
}

//Объявим функцию numOfChar() с параметрами letter и s, которая будет производить подсчет символов в строке
func numOfChar(letter rune, s string) {
	count := 0
	for _, ch := range s {
		if letter == ch {
			count++
		}
	}
	// печатаем исходную строку:
	fmt.Println("Исходная строка:", s)
	// печатаем результат подсчётов:
	fmt.Printf("Количество вхождений символа %c составляет %d \n", letter, count)
}

//Объявим функцию comfortCount с параметром temperatures, которая будет подсчитывать дни, когда температура воздуха была от 22 до 26 градусов включительно
func comfortCount(temperatures []int) {
	count := 0
	for _, t := range temperatures {
		if t >= 22 && t <= 26 {
			count++
		}
	}
	fmt.Printf("Количество тёплых дней в этом месяце: %d \n", count)
}

func main() {
	//Объявляем слайс flat, где перечислены все площади комнат в квратире
	flat := []float64{
		5.55, 22.19, 7.78, 26.86, 5.55,
		29.84, 22.19, 5.55, 16.85, 4.52,
	}

	hut := []float64{9.2, 3.5, 8.1, 2.3, 9.2, 4.2, 6.9}

	//Объявим слайсы, где перечислены температуры воздуха в мае 2017-18 года
	may2017 := []int{24, 26, 15, 10, 15, 19, 10, 1, 4, 7, 7, 7, 12, 14, 17,
		8, 9, 19, 21, 22, 11, 15, 19, 23, 15, 21, 16, 13, 25, 17, 19}
	may2018 := []int{20, 27, 23, 18, 24, 16, 20, 24, 18, 15, 19, 25, 24, 26,
		19, 24, 25, 21, 17, 11, 20, 21, 22, 23, 18, 20, 23, 18, 22, 23, 11}

	//Подсчитаем количесво элементов в слайсе с помощью функции len, сохраним это значение в переменную roomsNum. len (v Type) int
	roomsNum := len(flat)
	fmt.Println(roomsNum)

	//Объявим переменную-счетчик
	count1 := 0
	roomSize1 := 22.19

	//Объявим переменную sumArea, результатом вычисления которой будет сумма общей площади квартиры
	var sumArea float64

	//С помощью цикла for/range переберем все значения слайса, выявим интересующие и учтем их в переменной счетчике
	for _, room1 := range flat {
		if room1 == roomSize1 {
			count1 += 1
		}
		sumArea += room1
	}
	fmt.Printf("Комнат площадью %.2f кв.м.: %d\n", roomSize1, count1)

	fmt.Printf("Общая площадь квартиры составляет %.2f\n", sumArea)
	roomsEqual(5.55, flat)
	roomsEqual(9.2, hut)

	phrase := "Не волнуйтесь, если что-то не работает. " +
		"Если бы всё работало, вас бы уволили."
	numOfChar('с', phrase)

	comfortCount(may2017)
	comfortCount(may2018)
}
