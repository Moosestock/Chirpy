package main

import (
	"log"
	"net/http"
)

func main() {
	// Create a new ServeMux
	mux := http.NewServeMux()

	// Create a file server handler for the current directory
	fileServer := http.FileServer(http.Dir("."))

	// Add the file server as the handler for the root path
	mux.Handle("/", fileServer)

	// Create a new Server struct
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Start the server
	log.Println("Server starting on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
