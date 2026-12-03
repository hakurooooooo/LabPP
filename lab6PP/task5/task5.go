package task5

import (
	"errors"
	"fmt"
	"sync"
)

type Request struct {
	A, B     float64
	Operator string
}

type Response struct {
	Result float64
	Err    error
}

func calculate(req Request) Response {
	switch req.Operator {
	case "+":
		return Response{Result: req.A + req.B}
	case "-":
		return Response{Result: req.A - req.B}
	case "*":
		return Response{Result: req.A * req.B}
	case "/":
		if req.B == 0 {
			return Response{Err: errors.New("деление на ноль")}
		}
		return Response{Result: req.A / req.B}
	default:
		return Response{Err: fmt.Errorf("неизвестный оператор: %s", req.Operator)}
	}
}

func worker(requests <-chan Request, results chan<- Response, wg *sync.WaitGroup) {
	defer wg.Done()
	for req := range requests {
		results <- calculate(req)
	}
}

func Run() {
	fmt.Println("Таска 5")

	requests := make(chan Request)
	results := make(chan Response)

	// 3 воркера
	var wg sync.WaitGroup
	wg.Add(3)
	for i := 0; i < 3; i++ {
		go worker(requests, results, &wg)
	}

	// Клиент отправляет запросы
	ops := []Request{
		{10, 5, "+"},
		{10, 5, "-"},
		{10, 5, "*"},
		{10, 5, "/"},
		{7, 0, "/"},
		{3, 4, "?"},
	}
	go func() {
		for _, op := range ops {
			requests <- op
		}
		close(requests)
	}()

	// Ждём воркеров и закрываем results
	go func() {
		wg.Wait()
		close(results)
	}()

	for resp := range results {
		if resp.Err != nil {
			fmt.Println("Ошибка:", resp.Err)
		} else {
			fmt.Printf("Результат: %.2f\n", resp.Result)
		}
	}

	fmt.Println()
}
