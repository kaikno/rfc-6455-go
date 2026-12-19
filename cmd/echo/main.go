package main

import (
	"log"
	"net/http"
	"time"

	"github.com/kaikno/websocket/internal/websocket"
)

func main() {
	server := &http.Server{Addr: ":8080", Handler: http.HandlerFunc(echo), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("WebSocket echo server listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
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
