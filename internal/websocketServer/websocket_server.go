package websocketServer

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func WebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}
	defer conn.Close()

	log.Printf("Подключился: %s\n", conn.RemoteAddr())
	for {
		msgType, msg, err := conn.ReadMessage()
		if err != nil {
			log.Printf("Ошибка при чтении: %v", err)
			break
		}
		log.Printf("Получено сообщение: %s\n", string(msg))
		if err = conn.WriteMessage(msgType, msg); err != nil {
			log.Println(err)
			break
		}
	}
}

func RunServer() error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := fmt.Fprint(w, `{"status":"ready"}`)
		if err != nil {
			log.Printf("ошибка соединения : %v\n", err)
		}
	})
	mux.HandleFunc("/", WebSocket)
	log.Println("Запущен сервер ")

	return http.ListenAndServe(":30002", mux)

}
