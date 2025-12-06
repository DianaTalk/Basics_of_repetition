package main

import "fmt"

//Функция calcSquare возвращает результат вычисления площади прямоугольника
func calcSquare(x, y int) int {
	return x * y
}

//Функция calcRect возвращает значения периметра и площади
func calcRect(w, h int) (int, int) {
	perimeter := (w + h) * 2
	square := w * h
	return perimeter, square
}

//Функция comfortCount подсчитвывает количество теплых дней
func comfortCount1(temperature []int) int {

	count := 0
	for _, t := range temperature {
		if t >= 22 && t <= 26 {
			count++
		}
	}
	return count
}

//Функция calcCube вычисляет перметр и площадь куба
func calcCubeParametr(side int) (perimeter int, square int) {
	perimeter = side * 12
	square = side * side * 6
	return
}

//Объявим функцию, которая примет на вход длину ребра куба и количество кубов
func calcCube(side, quantity int) {
	//Вычислим периметр и площадь одного куба
	p3, s3 := calcCubeParametr(side)
	//Вычислим периметр и площадь нескольких кубов
	fullLength := p3 * quantity
	fullArea := s3 * quantity
	fmt.Printf("Для %d кубов с ребром %d м понадобится"+
		" %d м палок и %d кв. м стекла",
		quantity, side, fullLength, fullArea)

}

func main() {
	//Вычислим площадь трех разных комнат
	room1 := calcSquare(3, 5)
	room2 := calcSquare(4, 6)
	room3 := calcSquare(3, 6)

	roomsSum := room1 + room2 + room3
	fmt.Println(roomsSum)

	p, s := calcRect(6, 9)
	fmt.Printf("Периметр помещения равен %d, а площад равна %d \n", p, s)

	//Объявим слайс с ежедневной темературой
	may2017 := []int{24, 26, 15, 10, 15, 19, 10, 1, 4, 7, 7, 7, 12, 14, 17, 8, 9, 19, 21, 22, 11, 15, 19, 23, 15, 21, 16, 13, 25, 17, 19}

	niceDays := comfortCount1(may2017)
	fmt.Println("Количество тёплых дней в этом месяце:", niceDays)

	//Вычислим периметр и площадь кубов
	calcCube(3, 2)

}
