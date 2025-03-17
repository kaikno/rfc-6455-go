package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/kaikno/websocket/websocket"
)

func main() {
	http.HandleFunc("/", handleRequest)
	log.Println("Server started")
	http.ListenAndServe(":8080", nil)
}

func handleRequest(w http.ResponseWriter, req *http.Request) {
	ws, err := websocket.CreateConnection(w, req)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("New WebSocket connection established")

	err = ws.Handshake()
	if err != nil {
		fmt.Println(err)
		return
	}

	defer ws.Close()

	for {
		frame, err := ws.ReadFrame()
		if err != nil {
			fmt.Println("Error Decoding", err)
			return
		}

		switch frame.Opcode {
		case 8: // Close
			return
		case 9: // Ping
			frame.Opcode = 10
			fallthrough
		case 0: // Continuation
			fallthrough
		case 1: // Text
			fmt.Println("Received Text:", string(frame.Payload))
			fallthrough
		case 2: // Binary
			if err = ws.Send(frame); err != nil {
				fmt.Println("Error sending", err)
				return
			}
		}
	}
}
