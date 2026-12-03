package task3

import (
	"fmt"
	"math/rand"
	"time"
)

func generateNumbers(ch chan<- int) {
	for i := 0; i < 8; i++ {
		n := rand.Intn(100)
		ch <- n
		time.Sleep(200 * time.Millisecond)
	}
	close(ch)
}

func checkParity(numbers <-chan int, messages chan<- string) {
	for n := range numbers {
		if n%2 == 0 {
			messages <- fmt.Sprintf("Число %d — чётное", n)
		} else {
			messages <- fmt.Sprintf("Число %d — нечётное", n)
		}
	}
	close(messages)
}

func Run() {
	fmt.Println("Таска 3")

	numbers := make(chan int)
	messages := make(chan string)

	go generateNumbers(numbers)
	go checkParity(numbers, messages)

	// 2 актив канала
	for messages != nil || numbers != nil {
		select {
		case n, ok := <-numbers:
			if !ok {
				numbers = nil
				continue
			}
			fmt.Printf("Получено число: %d\n", n)
		case msg, ok := <-messages:
			if !ok {
				messages = nil
				continue
			}
			fmt.Println(msg)
		}
	}

	fmt.Println("select продемонстрировал приём из двух каналов.")
	fmt.Println()
}
