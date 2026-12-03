package main

import "fmt"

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
		"клещ1":   18,
		"клещ2":   19,
		"клещ3":   20,
		"клещ200": 13,
	}
	fmt.Printf("Средний возраст: %.2f\n", AverageAge(people))
}
