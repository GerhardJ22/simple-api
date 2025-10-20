package book

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// Handlers

// getAllBooks returns all books as JSON
func GetAllBooks(w http.ResponseWriter, r *http.Request) {
	booksMutex.Lock()
	defer booksMutex.Unlock()

	list := make([]Book, 0, len(books))
	for _, b := range books {
		list = append(list, b)
	}

	writeJSON(w, http.StatusOK, list)
}

// getBook returns one book by ID
func GetBook(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	booksMutex.Lock()
	defer booksMutex.Unlock()

	b, exists := books[id]
	if !exists {
		http.Error(w, "book not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

// createBook parses JSON body and stores a new book
func CreateBook(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title  string `json:"title"`
		Author string `json:"author"`
		Year   int    `json:"year"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if in.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	booksMutex.Lock()
	defer booksMutex.Unlock()
	id := nextID
	nextID++
	b := Book{
		ID:     id,
		Title:  in.Title,
		Author: in.Author,
		Year:   in.Year,
	}
	books[id] = b

	writeJSON(w, http.StatusCreated, b)
}

// updateBook updates an existing book
func UpdateBook(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	var in struct {
		Title  *string `json:"title"`
		Author *string `json:"author"`
		Year   *int    `json:"year"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	booksMutex.Lock()
	defer booksMutex.Unlock()

	b, exists := books[id]
	if !exists {
		http.Error(w, "book not found", http.StatusNotFound)
		return
	}

	if in.Title != nil {
		b.Title = *in.Title
	}
	if in.Author != nil {
		b.Author = *in.Author
	}
	if in.Year != nil {
		b.Year = *in.Year
	}
	books[id] = b

	writeJSON(w, http.StatusOK, b)
}

// deleteBook deletes a book by ID
func DeleteBook(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	booksMutex.Lock()
	defer booksMutex.Unlock()

	if _, exists := books[id]; !exists {
		http.Error(w, "book not found", http.StatusNotFound)
		return
	}
	delete(books, id)
	w.WriteHeader(http.StatusNoContent)
}

// Helpers

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	vars := mux.Vars(r)
	sid := vars["id"]
	if sid == "" {
		http.Error(w, "id missing", http.StatusBadRequest)
		return 0, false
	}
	id, err := strconv.Atoi(sid)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

// SeedData adds an example book to the store
func SeedData() {
	booksMutex.Lock()
	defer booksMutex.Unlock()
	b := Book{ID: nextID, Title: "The Go Programming Language", Author: "Alan A. A. Donovan", Year: 2015}
	books[nextID] = b
	nextID++
}
