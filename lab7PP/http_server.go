package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// Структура для парсинга JSON (Задание 4)
type UserData struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// Задание 5: Middleware для логирования
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Вызов следующего обработчика в цепочке
		next.ServeHTTP(w, r)

		// Логирование метода, URL и времени выполнения
		duration := time.Since(start)
		log.Printf("[Middleware] Метод: %s | URL: %s | Время выполнения: %v", r.Method, r.URL.Path, duration)
	})
}

// Обработчик GET /hello
func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "Привет, мир! Это GET запрос.")
}

// Обработчик POST /data
func dataHandler(w http.ResponseWriter, r *http.Request) {
	var data UserData

	// Декодирование JSON из тела запроса
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&data)
	if err != nil {
		http.Error(w, "Неверный формат JSON", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Вывод в консоль (согласно заданию)
	log.Printf("Получены данные от клиента -> Имя: %s, Email: %s, Возраст: %d", data.Name, data.Email, data.Age)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "Данные получены и обработаны"})
}

func main() {
	mux := http.NewServeMux()

	// Регистрация маршрутов (в Go 1.22+ можно указывать метод прямо в пути)
	mux.HandleFunc("GET /hello", helloHandler)
	mux.HandleFunc("POST /data", dataHandler)

	// Применение middleware ко всем маршрутам
	handler := loggingMiddleware(mux)

	log.Println("HTTP сервер запущен на http://localhost:8081")
	if err := http.ListenAndServe(":8081", handler); err != nil {
		log.Fatalf("Ошибка запуска HTTP сервера: %v", err)
	}
}
