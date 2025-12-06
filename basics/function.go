package main

import "fmt"

//Объявим функцию checkMail() с помощью ключевого слова func, которая будет осуществлять проверку наличия новых сообщений
func checkMail() {
	newMailsCount := 0

	if newMailsCount > 0 {
		fmt.Println("Пришло новое сообщение")
	} else {
		fmt.Println("Новых писем нет")
	}
}

//Объявим функцию hello с аргументами name и bonus типа string, которая будет приветствовать человека по имени и предлагать бонус
func hello(name, bonus string) {
	fmt.Println(name + ", приветствую тебя! Бери " + bonus)
}

//Объявим функцию sayHello, с аргументом currentHour типа int, которая правильно поприветствует, исходя из заданного времени суток
func sayHello(currentHour int) {
	if currentHour >= 4 && currentHour <= 11 {
		fmt.Println("Доброе утро")
	} else if currentHour >= 12 && currentHour <= 15 {
		fmt.Println("Добрый день")
	} else if currentHour >= 16 && currentHour <= 23 {
		fmt.Println("Добрый вечер")
	} else {
		fmt.Println("Доброй ночи")
	}
}

//Объявим функцию printFriendsCount, с аргументом FriendsCount типа int, которая в зависимости от заданного количества, правильно выведет количество друзей
func printFriendsCount(friendsCount int) {
	if friendsCount == 0 {
		fmt.Println("У тебя нет друзей")
	} else if friendsCount == 1 {
		fmt.Println("У тебя один друг")
	} else if friendsCount >= 2 && friendsCount <= 4 {
		fmt.Println("У тебя", friendsCount, "друга")
	} else if friendsCount >= 5 && friendsCount < 20 {
		fmt.Println("У тебя", friendsCount, "друзей")
	} else {
		fmt.Println("Ого, сколько у тебя друзей! Целых", friendsCount)
	}
}

//Объявим функцию printWords с нефиксированным числом агрументов, параметр words ([]string) будет представлять собой слайс строк, используем цикл for для перечисления аргументов
func printWords(words ...string) {
	for _, s := range words {
		fmt.Print(s + " ")
	}
}

//Объявим функцию, которая будет складывать значения двух первых числовых параметров и делить на третье
func sumdiv(a, b, c int) {
	var result int
	result = (a + b) / c
	fmt.Println(result)
}

//Объявим функцию, которая будет выводить заголовок и список гостей с индексами, используя цикл for
func printGuests(header string, guests ...string) {
	fmt.Println(header)
	for index, s := range guests {
		fmt.Println((index + 1), s)
	}
}

func main() {
	checkMail()
	hello("Максим", "печеньки")
	sayHello(2)
	sayHello(7)
	sayHello(14)
	sayHello(18)
	for i := 0; i <= 20; i++ {
		printFriendsCount(i)
	}
	printWords("Люк,", "я твой отец!")
	sumdiv(7, 8, 3)
	sumdiv(1000, 1200, 8)
	printGuests("Список гостей на 4 августа", "Вера", "Ринат",
		"Владимир", "Оксана", "Игорь")
}
