package main

import "fmt"

//анонимную функцию можно вызывать в качестве аргумента именованной функции
func printOnTrue(n func(a, b int) bool, s string) {
	if n(10, 20) {
		fmt.Println(s)
	}
}

//анонимная функция, которая ссылается на переменные из внешней области видимости образует замыкание
func makeAdder(initial int) func(int) int {
	//переменная sum находится в замыкании и сохраняет свое значение между вызовами возвращенной функции
	sum := initial
	return func(v int) int {
		sum += v
		return sum
	}
}

func main() {

	//анонимные функции можно присваивать переменным
	res := func(a, b int) bool { return a > b }(10, 20)
	fmt.Println(res)

	f := func(a, b int) bool { return a < b }
	result := f(20, 40)
	fmt.Println(result)

	n := func(a, b int) bool { return a < b }
	printOnTrue(n, "и правда меньше")

	//анонимную функцию можно выполнить немедленно
	func(msg string) { fmt.Println(msg) }("Выполнить немедленно")

	//для разных вызовов makeAdder создаются независимые sum
	a := makeAdder(0)
	fmt.Println(a(1)) // 1
	fmt.Println(a(2)) // 3

	b := makeAdder(100)
	fmt.Println(b(1)) // 101 — независимый счётчик
}
