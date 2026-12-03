package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lab3PP/mathutils"
	"lab3PP/stringutils"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// --- Задание 1 и 2: факториал ---
	fmt.Print("Введите целое число для вычисления факториала: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	n, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("Ошибка: введите корректное целое число")
		return
	}

	fact, err := mathutils.Factorial(n)
	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Printf("Факториал %d = %d\n", n, fact)
	}

	// --- Задание 3: переворот строки ---
	fmt.Print("\nВведите строку для переворота: ")
	line, _ := reader.ReadString('\n')
	line = strings.TrimRight(line, "\r\n")
	fmt.Printf("Перевёрнутая строка: %s\n", stringutils.Reverse(line))

	// --- Задание 4: массив из 5 целых чисел ---
	fmt.Println("\n--- Массив из 5 целых чисел ---")
	var arr [5]int
	for i := 0; i < len(arr); i++ {
		arr[i] = (i + 1) * 10
	}
	fmt.Println("Элементы массива:", arr)

	// --- Задание 5: срез из массива, добавление и удаление ---
	fmt.Println("\n--- Работа со срезом ---")
	slice := arr[:] // срез, ссылающийся на массив
	fmt.Println("Исходный срез:", slice)

	// Добавление элементов
	slice = append(slice, 60, 70)
	fmt.Println("После добавления 60, 70:", slice)

	// Удаление элемента по индексу 2 (значение 30)
	idx := 2
	slice = append(slice[:idx], slice[idx+1:]...)
	fmt.Println("После удаления элемента с индексом 2:", slice)

	// --- Задание 6: самая длинная строка в срезе ---
	fmt.Println("\n--- Поиск самой длинной строки ---")
	words := []string{"Go", "программирование", "код", "лабораторная", "Golang"}
	fmt.Println("Срез строк:", words)
	fmt.Printf("Самая длинная строка: %q\n", stringutils.Longest(words))
}
