package main

import (
	"Proxyserver/internal/websocketServer"
	"log"
)

func main() {

	if err := websocketServer.RunServer(); err != nil {
		log.Fatal("Ошибка запуска")
	}

}
