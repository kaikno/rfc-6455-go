package main

import (
	"log"
	"net/http"

	"github.com/kaikno/websocket/internal/websocket"
)

func main() {
	log.Fatal(http.ListenAndServe(":8080", http.HandlerFunc(echo)))
}

func echo(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Upgrade(w, r)
	if err != nil {
		return
	}
	defer conn.Close()
	for {
		kind, payload, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if err := conn.WriteMessage(kind, payload); err != nil {
			return
		}
	}
}
