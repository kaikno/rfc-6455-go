package main

import (
	"log"
	"net/http"
)

func main() {
	log.Fatal(http.ListenAndServe(":8080", http.HandlerFunc(echo)))
}

func echo(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("hello"))
}
