package main

import (
	"log"
	"net/url"

	"github.com/gorilla/websocket"
)

func main() {
	u := url.URL{Scheme: "ws", Host: "localhost:30002", Path: "/"}
	c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("Ошибка подключения:", err)
	}
	defer c.Close()

	// Отправляем сообщение
	err = c.WriteMessage(websocket.TextMessage, []byte("Привет, эхо!"))
	if err != nil {
		log.Fatal("Ошибка отправки:", err)
	}

	// Читаем ответ
	_, message, err := c.ReadMessage()
	if err != nil {
		log.Fatal("Ошибка чтения:", err)
	}
	log.Printf("Эхо-ответ: %s", message)
}
