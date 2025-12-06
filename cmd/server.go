package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
)

const (
	serverPort = ":8080"
)

func submitHandler(w http.ResponseWriter, r *http.Request) {
	var mu sync.Mutex
	mu.Lock()
	defer mu.Unlock()

	// TODO: queue worker job

	fmt.Println("successful write")
}

func main() {
	fmt.Printf("Server listening on port %s\n", serverPort)

	mux := http.NewServeMux()
	mux.HandleFunc("/submit", submitHandler)

	log.Fatal(http.ListenAndServe(serverPort, mux))
}
