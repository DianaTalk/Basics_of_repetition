package main

import "fmt"

func main() {
	//время в секундах необходимо перевести в количестве дней, часов, минут и секунд
	response := 424562
	secInDay := 60 * 60 * 24 // секунд в сутках

	days := response / secInDay
	hours := (response % secInDay) / 3600
	minuts := ((response % secInDay) % 3600) / 60
	seconds := (((response % secInDay) % 3600) % 60)

	fmt.Println(days, hours, minuts, seconds)

	//вычислим расход каллорий за минуту движения
	weight := 75.0  // вес
	height := 175.0 // рост
	dist := 9.75    // расстояние в км
	hours1 := 2.0   // время движения в часах
	k1 := 0.035     // первый коэффициент
	k2 := 0.029     // второй коэффициент

	meanSpeed := dist / hours1
	minutes := hours1 * 60

	spentCalories := ((k1 * weight) + ((meanSpeed * meanSpeed / height) * (weight * k2))) * minutes

	fmt.Printf("%.4f", spentCalories)

}
