package main

import (
	"log"
	"net/http"
	"fmt"
)

func main() {
	mux := http.NewServeMux()
	
	mux.Handle("/", http.FileServer(http.Dir(".")))

	s := http.Server{
		Addr: ":8080",
		Handler: mux,
	}

	fmt.Println("Starting server on port: " + s.Addr)
	log.Fatal(s.ListenAndServe())
}
