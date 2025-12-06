package main

import (
	"fmt"
	"strings"
)

func main() {
	hello := "Hello, world!"
	helloRU := "Привет, мир!"
	//длина строки определяется не количеством букв, а количеством байтов. В латиницу буква = 1 байту, в кириллице = 2 байтам
	fmt.Println(len(hello), len(helloRU))
	//строки представлены в кодировке UTF-8, выведем их как последовательность байтов
	fmt.Println([]byte(hello))
	fmt.Println([]byte(helloRU))
	//для посимвольной работы нужно привести строку к слайсу рун
	runes := []rune(hello)
	fmt.Println(len(runes))
	fmt.Println(runes)

	helloBytes := []byte{208, 159, 209, 128, 208, 184, 208, 178, 208,
		181, 209, 130, 44, 32, 208, 188, 208, 184, 209, 128, 33}
	helloRunes := []rune{1055, 1088, 1080, 1074, 1077, 1090, 44, 32,
		1084, 1080, 1088, 33}
	//выполним обратную операцию. Слайс байт содержит кодировку UTF-8, а слайс рун - Unicode
	fmt.Println(string(helloBytes))
	fmt.Println(string(helloRunes))

	//сделаем срез из строки
	subStr := hello[:5]
	ch := subStr[len(subStr)-1]
	fmt.Println(string(ch), subStr)

	//переведем строку в нижний регистр с помощью функции ToLower. func strings.ToLower(s string) string
	status := "ВСЁ ИДЁТ ПО ПЛАНУ"
	fmt.Println(strings.ToLower(status))
	//переведем строку в нижний регистр с помощью функции ToUpper. func strings.ToUpper(s string) string
	alarm := "всё сломалось, проект не работает!"
	fmt.Println(strings.ToUpper(alarm))

	massage := "Алиса, который час?"
	//проверим слово в начале с помощью функции HasPrefix. func strings.HasPrefix (s string, prefix string) bool(возвращает true если строка начинается с prefix)
	//func strings.HasSuffix(s string, suffix string) bool(возвращает true если строка заканчивается на suffix)
	//также имеется функция для поиска Contains. func strings.Contains(s string, subStr string) boll(возвращает true если строка s содержит subStr)
	if strings.HasPrefix(massage, "Алиса") {
		fmt.Println("Запрос направлен Алисе")
	}

	msg := "Сегодня вы сожгли 500 калорий"
	cats := "Котики важны. Котики улучшают эмоциональное здоровье."
	//функция ReplaceAll заменяет все вхождения подстрок с old на new. func strings.ReplaceAll (s string, old string, new string) string
	workout := strings.ReplaceAll(cats, "Котики", "Тренировки")
	//функция Index выводит позицию первого вхождения substr(в байтах). func strings.Index(s string, substr string) int
	fmt.Println(strings.Index(msg, "500"))
	fmt.Println(workout)
	//Функция Replace заменяет old на new n раз, если n меньше нуля, заменяются все вхождения. func strings.Replace(s string, old string, new string, n int) string
	fmt.Println(strings.Replace(cats, "Котики", "Тренировки", 1))

	msg1 := "\r\n Алиса, который час? \n "
	//Удалим с начала и с конца строки все пробелы и скрытые символы с помощью функции TrimSpace. func strings.TrimSpace (s string) string
	msg1 = strings.TrimSpace(msg1)
	//Функция TrimPrefix удаляет с начала строки substr. func strings.TrimPrefix(s string, substr string) string
	//TrimSuffix удаляет с конца строки
	fmt.Println(strings.TrimPrefix(msg1, "Алиса, "))
	//Repeat повторяет строку столько раз, сколько передано в count. func strings.Repeat(s string, count int) string
	fmt.Println(strings.Repeat(msg1, 2))

	weight := 75.0  // вес
	height := 175.0 // рост
	steps := 8462.0 // количество пройденных за день шагов
	hours := 2.0    // время движения в часах
	lenStep := 0.65 // длина одного шага в метрах

	dist := steps * lenStep / 1000

	var achievement string

	if dist > 6.5 {
		achievement = "Отличный результат! Цель достигнута."
	} else if dist < 6.5 && dist > 3.9 {
		achievement = "Неплохо! День был продуктивным."
	} else if dist < 3.9 && dist > 2 {
		achievement = "Маловато, но завтра наверстаем!"
	} else {
		achievement = "Лежать тоже полезно. Главное — участие, а не победа!"
	}

	meanSpeed := dist / hours
	minutes := hours * 60

	spentCalories := (0.035*weight + (meanSpeed*meanSpeed/height)*0.029*weight) * minutes
	fmt.Printf("Сегодня вы прошли %.2f км и затратили %.2f килокалорий.\n", dist, spentCalories)

	fmt.Printf("Сегодня вы прошли %d шагов.\nПройденная дистанция %.2f км.\nВы сожгли %.2f ккал.\n%s\n", int(steps), dist, spentCalories, achievement)

}
