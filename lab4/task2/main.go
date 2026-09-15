package main

import "fmt"

// AverageAge возвращает средний возраст всех людей в карте
func AverageAge(people map[string]int) float64 {
	if len(people) == 0 {
		return 0
	}
	sum := 0
	for _, age := range people {
		sum += age
	}
	return float64(sum) / float64(len(people))
}

func main() {
	people := map[string]int{
		"Анна":  25,
		"Иван":  30,
		"Мария": 22,
		"Пётр":  35,
	}
	fmt.Printf("Средний возраст: %.2f\n", AverageAge(people))
}
