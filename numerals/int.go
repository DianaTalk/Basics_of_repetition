package main

import "fmt"

func main() {
	x := 2023
	fmt.Println(x, 0x7E7, 03747, 0b11111100111)
	y := 40 - 11
	fmt.Println(y, 7+6)

	var m int64 = 123
	n := 20
	//для вычисления необходимо привести переменные к одному типу
	m += int64(n)
	fmt.Println(m)

	var l int16 = 32700
	var i uint8 = 255
	//приведения типов могут давать неожиданные результаты
	fmt.Println(l+int16(i), i+uint8(l), int32(l)+int32(i))

}
