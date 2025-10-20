package main

import (
	"log"
	"net/http"
	"simple-api/book"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()

	// Routes
	r.HandleFunc("/books", book.GetAllBooks).Methods("GET")
	r.HandleFunc("/books/{id}", book.GetBook).Methods("GET")
	r.HandleFunc("/books", book.CreateBook).Methods("POST")
	r.HandleFunc("/books/{id}", book.UpdateBook).Methods("PUT")
	r.HandleFunc("/books/{id}", book.DeleteBook).Methods("DELETE")

	// Seed with an example book
	book.SeedData()

	addr := ":9000"
	log.Printf("Server listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
