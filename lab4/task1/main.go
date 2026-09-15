package main

import "fmt"

func main() {
	// Создаём карту с именами и возрастами
	people := map[string]int{
		"Анна":  25,
		"Иван":  30,
		"Мария": 22,
		"Пётр":  35,
	}

	// Добавляем нового человека
	people["Ольга"] = 28

	// Выводим все записи
	fmt.Println("Список людей:")
	for name, age := range people {
		fmt.Printf("%s — %d лет\n", name, age)
	}
}
