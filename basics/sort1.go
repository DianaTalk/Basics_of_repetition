package main

import (
	"fmt"
	"sort"
)

// Объявим функцию getSortedKeys для сортировки мапы по ключу
func getSortedKeys1(collection map[int]string) []int {

	//Объявим функцию в виде нулевого слайса, для последующего добавления ключей из мапы. make(t Type, size ...Type) Type
	keys := make([]int, 0)

	//переберем ключи мапы и добавим их в наш нулевой слайс. append(slice []Type, elems ...Type) []Type
	for key := range collection {
		keys = append(keys, key)
	}

	//Осуществим сортировку ключей слайса с помощью функции Ints из пакета sort. sort.Ints(x []int)
	sort.Ints(keys)
	//Вернем отсортированный слайс ключей
	return keys

}

func main() {
	moves := map[int]string{
		1991: "Терминатор 2: Судный день",
		1984: "Терминатор",
		2009: "Терминатор: Да придет спаситель",
		2003: "Терминатор 3: Восстание машин",
		2015: "Терминатор: Генезис",
		2019: "Терминатор: Темные судьбы",
	}

	//Объявим функцию сортировки мапы
	sortedMoves := getSortedKeys1(moves)

	for _, mov := range sortedMoves {
		fmt.Println("Год выхода:", mov, "Фильм:", moves[mov])
	}
}
