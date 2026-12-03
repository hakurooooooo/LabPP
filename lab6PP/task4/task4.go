package task4

import (
	"fmt"
	"sync"
)

var counter int
var mu sync.Mutex

// incrementWithMutex — с защитой
func incrementWithMutex(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 1000; i++ {
		mu.Lock()
		counter++
		mu.Unlock()
	}
}

// гонка данных
func incrementWithoutMutex(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 1000; i++ {
		counter++
	}
}

func Run() {
	fmt.Println("Таска 4")

	// Без мьютекса
	counter = 0
	var wg1 sync.WaitGroup
	wg1.Add(5)
	for i := 0; i < 5; i++ {
		go incrementWithoutMutex(&wg1)
	}
	wg1.Wait()
	fmt.Printf("Без мьютекса: counter = %d (ожидалось 5000)\n", counter)

	counter = 0
	var wg2 sync.WaitGroup
	wg2.Add(5)
	for i := 0; i < 5; i++ {
		go incrementWithMutex(&wg2)
	}
	wg2.Wait()
	fmt.Printf("С мьютексом:  counter = %d (ожидалось 5000)\n", counter)

	fmt.Println()
	fmt.Println("Почему без мьютекса меньше 5000?")
	fmt.Println("  counter++ — это 3 операции: чтение → сложение → запись.")
	fmt.Println("  Две горутины могут прочитать одно значение, обе прибавить")
	fmt.Println("  и обе записать одно и то же — одна инкрементация теряется.")
	fmt.Println("  Проверить гонку: go run -race .")
	fmt.Println()
}
