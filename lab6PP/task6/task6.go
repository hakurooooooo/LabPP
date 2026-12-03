package task6

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Job struct {
	ID   int
	Text string
}

type Result struct {
	ID       int
	Original string
	Reversed string
}

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("[Воркер %d] обрабатывает задачу %d: %q\n", id, job.ID, job.Text)
		results <- Result{
			ID:       job.ID,
			Original: job.Text,
			Reversed: reverse(job.Text),
		}
	}
}

func Run() {
	fmt.Println("Таска 6")

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите количество воркеров: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	numWorkers, err := strconv.Atoi(input)
	if err != nil || numWorkers < 1 {
		fmt.Println("Некорректный ввод, использую 3 воркера по умолчанию.")
		numWorkers = 3
	}

	tasks := []string{
		"hello",
		"программирование",
		"канал",
		"горутина",
		"mutex",
		"worker pool",
		"Привет, мир!",
		"abcdef",
	}

	jobs := make(chan Job, len(tasks))
	results := make(chan Result, len(tasks))
	// Запуск воркеров
	var wg sync.WaitGroup
	wg.Add(numWorkers)
	for i := 1; i <= numWorkers; i++ {
		go worker(i, jobs, results, &wg)
	}
	// Отправка задач
	go func() {
		for i, t := range tasks {
			jobs <- Job{ID: i + 1, Text: t}
		}
		close(jobs)
	}()
	// Ждём воркеров и закрываем results
	go func() {
		wg.Wait()
		close(results)
	}()

	fmt.Println("\n--- Результаты ---")
	for res := range results {
		fmt.Printf("Задача %d: %q → %q\n", res.ID, res.Original, res.Reversed)
	}

	fmt.Println()
	fmt.Println("Все задачи обработаны.")
	fmt.Println()
}
