package main

import "fmt"

func main() {

	//Объявляем перемнную check, которя проверяет действительность утверждения и выведем в терминал результат
	check := 2*2 > 6
	fmt.Println(check)

	check = 2*2 == 4
	fmt.Println(check)

	//Объявляем и инициализируем переменную beaufort
	beaufort := 50
	//С помощью конструкции if/else проверим достоверность утверждения
	if beaufort == 0 {
		fmt.Println("Штиль")
	} else {
		fmt.Println("Есть ветер")
	}

	//Объявим цикл с помощью for, в теле которого проверим выполнение условий, результат выведем в терминал
	for messagesCount := 0; messagesCount < 6; messagesCount++ {
		if messagesCount > 0 {
			fmt.Println("Новых сообщений:", messagesCount)
		} else {
			fmt.Println("Новых сообщений нет")
		}
	}

	//Объявим цикл с помощью for, в теле которого проверим выполнение условий, результат выведем в терминал
	for currentHour := 0; currentHour < 24; currentHour++ {
		fmt.Println("На часах", currentHour, "ч.")
		if currentHour < 5 {
			fmt.Println("Доброй ночи!")
		} else if currentHour < 11 {
			fmt.Println("Доброе утро!")
		} else if currentHour < 17 {
			fmt.Println("Добрый день!")
		} else {
			fmt.Println("Добрый вечер!")
		}
	}

	//Объявим цикл с помощью ключевого слова for, в теле которого проверим выполнение условий множественного ветвления с помощью консрукции else/if
	for messagesCount1 := 0; messagesCount1 < 11; messagesCount1++ {
		if messagesCount1 == 0 {
			fmt.Println("У вас нет новых сообщений")
		} else if messagesCount1 == 1 {
			fmt.Println("У вас одно новое сообщение")
		} else if messagesCount1 <= 4 {
			fmt.Println("У вас", messagesCount1, "новых сообщения")
		} else {
			fmt.Println("У вас", messagesCount1, "новых сообщений")
		}
	}

}
