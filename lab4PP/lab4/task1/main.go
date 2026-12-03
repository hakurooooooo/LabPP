package main

import "fmt"

func main() {

	people := map[string]int{
		"кабан1":   322,
		"кабан2":   115,
		"кабан3":   337,
		"кабан228": 52,
	}

	people["кабан5"] = 8

	fmt.Println("Список людей:")
	for name, age := range people {
		fmt.Printf("%s — %d лет\n", name, age)
	}
}
