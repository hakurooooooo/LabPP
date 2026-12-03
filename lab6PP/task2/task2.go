package task2

import "fmt"

func generateFibonacci(n int, ch chan<- int) {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		ch <- a
		a, b = b, a+b
	}
	close(ch)
}

// читает из канала и печатает
func readFibonacci(ch <-chan int) {
	fmt.Print("Числа Фибоначчи: ")
	for v := range ch {
		fmt.Printf("%d ", v)
	}
	fmt.Println()
}

func Run() {
	fmt.Println("Таска 2")

	ch := make(chan int)         // небуферизованный
	go generateFibonacci(10, ch) // горутина-производитель
	readFibonacci(ch)            // читаем в main

	fmt.Println()
	fmt.Println("Объяснение close():")
	fmt.Println("  - close(ch) сообщает читателю, что данные закончились")
	fmt.Println("  - range по каналу автоматически завершается после close()")
	fmt.Println("  - без close() range висел бы вечно в ожидании данных")
	fmt.Println()
}
