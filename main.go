package main

import (
	"fmt"
	"log"
	"net/http" // Go's standard library for http clients and servers
	"sync"
)

// struct allows to group related data together
type Task struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

// In-memory storage for tasks.
// the key is the task ID and the value is the Task struct
var tasks = make(map[int]Task)

// keeps track of the next availble task ID
var nextID = 1

// protects the tasks map from concurrent access
var mu sync.RWMutex

func main() {
	// Register the home route
	http.HandleFunc("/", homeHandler)

	// registers the CRUD api routes
	http.HandleFunc("GET /tasks", getTasksHandler)
	http.HandleFunc("GET /tasks/{id}", getTaskHandler)
	http.HandleFunc("POST /tasks", createTaskHandler)
	http.HandleFunc("PUT /tasks/{id}", updateTaskHandler)
	http.HandleFunc("DELETE /tasks/{id}", deleteTaskHandler)

	fmt.Println("Server running on port 8080")

	// Start the HTTP server
	log.Fatal(http.ListenAndServe(":8080", nil))
}
