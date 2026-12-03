package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
	defer listener.Close()
	log.Println("TCP сервер запущен на порту 8080")

	// Контекст для graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup

	// Канал для завершения главного цикла
	go func() {
		<-ctx.Done()
		log.Println("Получен сигнал завершения. Останавливаю сервер...")
		listener.Close() // Закрытие listener прервет Accept()
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			// Если ошибка возникла из-за закрытия listener (при graceful shutdown)
			select {
			case <-ctx.Done():
				log.Println("Сервер остановлен. Ожидание завершения активных соединений...")
				wg.Wait()
				log.Println("Все соединения закрыты. Выход.")
				return
			default:
				log.Printf("Ошибка принятия соединения: %v", err)
				continue
			}
		}

		// Задача 3: Асинхронная обработка через горутины
		wg.Add(1)
		go handleConnection(conn, &wg)
	}
}

func handleConnection(conn net.Conn, wg *sync.WaitGroup) {
	defer wg.Done()
	defer conn.Close()

	log.Printf("Новое соединение от: %s", conn.RemoteAddr().String())

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := scanner.Text()
		log.Printf("Получено от %s: %s", conn.RemoteAddr().String(), msg)

		// Отправка подтверждения
		response := fmt.Sprintf("Сервер подтвердил получение: %s\n", msg)
		conn.Write([]byte(response))
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Ошибка чтения от %s: %v", conn.RemoteAddr().String(), err)
	}
	log.Printf("Соединение с %s закрыто", conn.RemoteAddr().String())
}
