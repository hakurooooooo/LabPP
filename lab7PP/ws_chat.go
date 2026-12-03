package main

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Менеджер подключений (Хаб)
type Hub struct {
	clients    map[*websocket.Conn]bool
	broadcast  chan []byte
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	mu         sync.RWMutex
}

func newHub() *Hub {
	return &Hub{
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
	}
}

func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Println("Клиент подключился")

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.Close()
			}
			h.mu.Unlock()
			log.Println("Клиент отключился")

		case message := <-h.broadcast:
			h.mu.RLock()
			// Рассылка сообщения всем подключенным клиентам
			for client := range h.clients {
				err := client.WriteMessage(websocket.TextMessage, message)
				if err != nil {
					log.Printf("Ошибка отправки: %v", err)
					client.Close()
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Разрешаем подключения с любых источников (для тестов)
	},
}

func wsHandler(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println("Ошибка апгрейда до WebSocket:", err)
			return
		}

		// Регистрация клиента
		hub.register <- conn

		// Чтение сообщений от клиента
		go func() {
			defer func() {
				hub.unregister <- conn
			}()
			for {
				_, message, err := conn.ReadMessage()
				if err != nil {
					break
				}
				// Отправка полученного сообщения в канал для рассылки
				hub.broadcast <- message
			}
		}()
	}
}

// Простая HTML страница для тестирования чата
const htmlPage = `
<!DOCTYPE html>
<html>
<head><title>Go WebSocket Chat</title></head>
<body>
    <h2>Чат на WebSocket</h2>
    <div id="chat" style="height:200px; overflow-y:scroll; border:1px solid #ccc; padding:10px;"></div>
    <input type="text" id="msg" placeholder="Введите сообщение..." style="width: 300px;">
    <button onclick="send()">Отправить</button>

    <script>
        const ws = new WebSocket("ws://localhost:8082/ws");
        const chat = document.getElementById("chat");
        
        ws.onmessage = function(event) {
            chat.innerHTML += "<p>" + event.data + "</p>";
        };

        function send() {
            const input = document.getElementById("msg");
            ws.send(input.value);
            input.value = "";
        }
    </script>
</body>
</html>
`

func main() {
	hub := newHub()
	go hub.run()

	http.HandleFunc("/ws", wsHandler(hub))

	// Отдача HTML страницы для тестирования в браузере
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(htmlPage))
	})

	log.Println("WebSocket сервер запущен на http://localhost:8082")
	log.Println("Откройте эту ссылку в нескольких вкладках браузера для теста чата")
	if err := http.ListenAndServe(":8082", nil); err != nil {
		log.Fatalf("Ошибка запуска WS сервера: %v", err)
	}
}
