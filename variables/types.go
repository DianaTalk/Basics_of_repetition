package main

import (
	"fmt"
	"strconv"
)

func main() {
	one := 1
	two := "2"
	three := 3.0

	//Для приведения к типу string целого числа используется func strconv.Itoa (i int) string, а для float рациональней использовать func fmt.Sprint(a ...any) string

	result := "Суммой чисел " + strconv.Itoa(one) + ", " + two + " и " + fmt.Sprint(three) + " будет 6."
	fmt.Println(result)
}
