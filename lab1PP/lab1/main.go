package main

import (
	"fmt"
	"time"
)

// sumAndDiff вычисляет сумму и разность двух чисел
func sumAndDiff(a, b float64) (float64, float64) {
	return a + b, a - b
}

func main() {
	// Задание 1: Время и дата
	fmt.Println("--- Задание 1: Текущее время и дата ---")
	currentTime := time.Now()
	formattedTime := currentTime.Format("02.01.2006 15:04:05")
	fmt.Println("Текущее время:", formattedTime)
	fmt.Println()

	// Задание 2: Переменные разных типов
	fmt.Println("--- Задание 2: Переменные различных типов ---")
	var intVar int = 42
	var floatVar float64 = 3.14159
	var stringVar string = "Привет, Go!"
	var boolVar bool = true

	fmt.Printf("int: %d\n", intVar)
	fmt.Printf("float64: %.2f\n", floatVar)
	fmt.Printf("string: %s\n", stringVar)
	fmt.Printf("bool: %t\n", boolVar)
	fmt.Println()

	// Задание 3: Краткая форма объявления
	fmt.Println("--- Задание 3: Краткая форма объявления переменных ---")
	shortInt := 100
	shortFloat := 9.99
	shortString := "Краткое объявление"
	shortBool := false

	fmt.Printf("shortInt: %d\n", shortInt)
	fmt.Printf("shortFloat: %.2f\n", shortFloat)
	fmt.Printf("shortString: %s\n", shortString)
	fmt.Printf("shortBool: %t\n", shortBool)
	fmt.Println()

	// Задание 4: Арифметика с целыми числами
	fmt.Println("--- Задание 4: Арифметические операции с целыми числами ---")
	num1 := 15
	num2 := 4

	fmt.Printf("Числа: %d и %d\n", num1, num2)
	fmt.Printf("Сложение: %d\n", num1+num2)
	fmt.Printf("Вычитание: %d\n", num1-num2)
	fmt.Printf("Умножение: %d\n", num1*num2)
	fmt.Printf("Деление: %d\n", num1/num2)
	fmt.Printf("Остаток: %d\n", num1%num2)
	fmt.Println()

	// Задание 5: Сумма и разность float
	fmt.Println("--- Задание 5: Сумма и разность float64 ---")
	f1 := 10.5
	f2 := 4.2
	sum, diff := sumAndDiff(f1, f2)

	fmt.Printf("Числа: %.2f и %.2f\n", f1, f2)
	fmt.Printf("Сумма: %.2f\n", sum)
	fmt.Printf("Разность: %.2f\n", diff)
	fmt.Println()

	// Задание 6: Среднее значение
	fmt.Println("--- Задание 6: Среднее значение трех чисел ---")
	a := 10.0
	b := 20.0
	c := 30.0
	average := (a + b + c) / 3.0

	fmt.Printf("Числа: %.2f, %.2f, %.2f\n", a, b, c)
	fmt.Printf("Среднее: %.2f\n", average)
}
