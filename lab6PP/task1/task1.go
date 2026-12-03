package task1

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func factorial(n int, wg *sync.WaitGroup) {
	defer wg.Done()
	result := uint64(1)
	for i := 2; i <= n; i++ {
		result *= uint64(i)
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Printf("[Горутина 1] Факториал %d = %d\n", n, result)
}

func randomNumbers(count int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < count; i++ {
		n := rand.Intn(100)
		fmt.Printf("[Горутина 2] Случайное число %d: %d\n", i+1, n)
		time.Sleep(150 * time.Millisecond)
	}
}

func harmonicSum(n int, wg *sync.WaitGroup) {
	defer wg.Done()
	sum := 0.0
	for i := 1; i <= n; i++ {
		sum += 1.0 / float64(i)
		time.Sleep(80 * time.Millisecond)
	}
	fmt.Printf("[Горутина 3] Сумма гармонического ряда до %d = %.4f\n", n, sum)
}

func Run() {
	fmt.Println("Таска 1")
	start := time.Now()

	var wg sync.WaitGroup
	wg.Add(3)

	go factorial(10, &wg)
	go randomNumbers(5, &wg)
	go harmonicSum(10, &wg)

	wg.Wait()

	fmt.Printf("Все горутины завершены за %v\n", time.Since(start))
	fmt.Println("(последовательно было бы 2.55с, параллельно 1с)")
	fmt.Println()
}
