package main

import "fmt"

func main() {
	people := map[string]int{
		"Анна":  25,
		"Иван":  30,
		"Мария": 22,
	}

	var name string
	fmt.Print("Введите имя для удаления: ")
	fmt.Scan(&name)

	if _, ok := people[name]; ok {
		delete(people, name)
		fmt.Printf("Запись \"%s\" удалена.\n", name)
	} else {
		fmt.Printf("Запись \"%s\" не найдена.\n", name)
	}

	fmt.Println("Оставшиеся записи:")
	for n, age := range people {
		fmt.Printf("%s — %d\n", n, age)
	}
}
