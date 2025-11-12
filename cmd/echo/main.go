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
	conn.Close()
}
