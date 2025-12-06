package main

import (
	"errors"
	"fmt"
	"math/rand"
)

// Создадим ошибку статически. func errors.New(text string) error
var ErrZeroDivider = errors.New("делитель не должен быть равен нулю")

func simpleDivider(divisible, divider int) (int, error) {
	var result int

	//проверим, что делитель не равен нулю
	if divider == 0 {
		// возвращаем ошибку
		return result, ErrZeroDivider
	}

	result = divisible / divider
	return result, nil
}

func main() {

	//случайное число от 0 до 2
	a := rand.Intn(3)
	divResult, err := simpleDivider(1, a)

	//проверим, что при выполнении функции не произошла ошибка
	if err != nil {
		//формируем итоговое сообщение с проблемой и дополняем описанием предыдущей ошибки. func fmt.Errorf(format string, a ...any) error
		err := fmt.Errorf("ошибка в ходе выполнения программы: %v", err)
		fmt.Println(err)
		return
	}
	fmt.Println(divResult)

}
