package book

import(
	"sync"
)

// Book represents a simple resource
type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

// In-memory store and mutex for concurrency safety
var (
	books      = make(map[int]Book)
	nextID     = 1
	booksMutex sync.Mutex
)