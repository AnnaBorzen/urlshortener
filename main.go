package main

import (
	"log"
	"net/http"
)

func main() {
	srv := NewServer()
	log.Printf("Server starting on %s\n", ":8085")
	if err := srv.Start(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Could not start server: %v\n", err)
	}
}
