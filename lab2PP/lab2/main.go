package main

import (
	"fmt"
)

// checkSign - функция, возвращающая "Positive", "Negative" или "Zero"
func checkSign(num int) string {
	if num > 0 {
		return "Positive"
	} else if num < 0 {
		return "Negative"
	}
	return "Zero"
}

// getStringLength - функция, возвращающая длину строки
func getStringLength(s string) int {
	return len(s)
}

// Rectangle - структура для представления прямоугольника
type Rectangle struct {
	Width  float64
	Height float64
}

// Area - метод для вычисления площади прямоугольника
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// getAverage - функция, возвращающая среднее значение двух целых чисел
func getAverage(a, b int) float64 {
	return float64(a+b) / 2.0
}

func main() {
	// =========================================================================
	// Задание 1: Определение четности/нечетности числа
	// =========================================================================
	fmt.Println("--- Задание 1: Четное или нечетное число ---")
	var number int
	fmt.Print("Введите целое число: ")
	fmt.Scan(&number) // Считываем ввод пользователя

	if number%2 == 0 {
		fmt.Printf("Число %d - четное\n", number)
	} else {
		fmt.Printf("Число %d - нечетное\n", number)
	}
	fmt.Println()

	// =========================================================================
	// Задание 2: Positive, Negative или Zero
	// =========================================================================
	fmt.Println("--- Задание 2: Знак числа ---")
	var testNum int
	fmt.Print("Введите число для проверки знака: ")
	fmt.Scan(&testNum)

	result := checkSign(testNum)
	fmt.Printf("Число %d - %s\n", testNum, result)
	fmt.Println()

	// =========================================================================
	// Задание 3: Цикл for от 1 до 10
	// =========================================================================
	fmt.Println("--- Задание 3: Числа от 1 до 10 ---")
	for i := 1; i <= 10; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println() // Перенос строки после цикла
	fmt.Println()

	// =========================================================================
	// Задание 4: Длина строки
	// =========================================================================
	fmt.Println("--- Задание 4: Длина строки ---")
	var inputString string
	fmt.Print("Введите строку: ")
	fmt.Scan(&inputString) // Внимание: Scan считывает только одно слово (до пробела)

	length := getStringLength(inputString)
	fmt.Printf("Длина строки \"%s\": %d символов\n", inputString, length)
	fmt.Println()

	// =========================================================================
	// Задание 5: Структура Rectangle и метод Area
	// =========================================================================
	fmt.Println("--- Задание 5: Площадь прямоугольника ---")
	rect := Rectangle{
		Width:  5.0,
		Height: 3.0,
	}

	area := rect.Area()
	fmt.Printf("Прямоугольник %.2f x %.2f\n", rect.Width, rect.Height)
	fmt.Printf("Площадь: %.2f\n", area)
	fmt.Println()

	// =========================================================================
	// Задание 6: Среднее значение двух целых чисел
	// =========================================================================
	fmt.Println("--- Задание 6: Среднее значение двух чисел ---")
	var num1, num2 int
	fmt.Print("Введите первое целое число: ")
	fmt.Scan(&num1)
	fmt.Print("Введите второе целое число: ")
	fmt.Scan(&num2)

	avg := getAverage(num1, num2)
	fmt.Printf("Среднее значение %d и %d: %.2f\n", num1, num2, avg)
}
