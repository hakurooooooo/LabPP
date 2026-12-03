package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	// Задача 2: Подключение к серверу
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		log.Fatalf("Ошибка подключения к серверу: %v", err)
	}
	defer conn.Close()

	fmt.Print("Введите сообщение для сервера: ")
	reader := bufio.NewReader(os.Stdin)
	message, _ := reader.ReadString('\n')
	message = strings.TrimSpace(message)

	// Отправка сообщения
	_, err = conn.Write([]byte(message + "\n"))
	if err != nil {
		log.Fatalf("Ошибка отправки: %v", err)
	}

	// Ожидание и чтение ответа
	response, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		log.Fatalf("Ошибка чтения ответа: %v", err)
	}

	fmt.Printf("Ответ сервера: %s", response)
	// Соединение закроется автоматически благодаря defer conn.Close()
}
