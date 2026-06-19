package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// help the main.go see css too
	http.Handle("/static/",http.StripPrefix("/static/",http.FileServer(http.Dir("static"))))

	http.HandleFunc("/{$}", homeHandler)
	http.HandleFunc("/makeascii",makeAsciiHandler)
	http.HandleFunc("/asciiart", asciiHandler)

	log.Println("Starting Server on: " + port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

