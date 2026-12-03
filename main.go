package main

import (
	"fmt"
	"log"
	"net/http" // Go's standard library for http clients and servers
	"sync"

	"github.com/joho/godotenv"
)

// In-memory storage for tasks.
// the key is the task ID and the value is the Task struct
var tasks = make(map[int]Task)

// keeps track of the next availble task ID
var nextID = 1

// protects the tasks map from concurrent access
var mu sync.RWMutex

func main() {
	// Loads environment variables from the .env file.
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using system environment variables")
	}
	// Establishes a connection to PostgreSQL
	if err := connectDB(); err != nil {
		log.Fatal(err)
	}

	// Closes the database connection pool when the application exits
	defer db.Close()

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
