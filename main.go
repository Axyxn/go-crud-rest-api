package main

import (
	"encoding/json"
	"fmt"
	"net/http" // Go's standard library for http clients and servers
	"strconv"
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

func init() {
	tasks[1] = Task{
		ID:          1,
		Title:       "Learn Go",
		Description: "Build a CRUD REST API",
		Completed:   false,
	}

	tasks[2] = Task{
		ID:          2,
		Title:       "Learn SQL",
		Description: "Understand database queries",
		Completed:   true,
	}

	nextID = 3
}

// homeHandler handles incoming HTTP requests
// w(ReponseWriter): used to send http responses to the client
// r(Request): contains information about the incoming HTTP request
func homeHandler(w http.ResponseWriter, r *http.Request) {

	// r.Method gives the http method used by the incoming request
	fmt.Println("HTTP Method:", r.Method)

	fmt.Fprintln(w, "Welcome to Go CRUD API!")
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	/* task := Task{
		ID:          1,
		Title:       "Learn Go",
		Description: "Build a CRUD REST API",
		Completed:   false,
	} */

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	task, exists := tasks[id]

	if !exists {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	// tells the client that reponse body contains json data
	w.Header().Set("Content-Type", "application/json")

	// json.NewEncoder(w) creates a json encoder that write to w
	// .Encode(task) converts Go struct into json
	json.NewEncoder(w).Encode(task)
}

func createTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Println(task)

	w.WriteHeader(http.StatusCreated)
}

func getTasksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// declares an empty slice of task structs
	var taskList []Task

	for _, task := range tasks {
		taskList = append(taskList, task)
	}

	json.NewEncoder(w).Encode(tasks)
}

func main() {
	// Register HTTP handlers
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/task", getTaskHandler)
	http.HandleFunc("/create-task", createTaskHandler)
	http.HandleFunc("GET /tasks", getTasksHandler)
	http.HandleFunc("GET /tasks/{id}", getTaskHandler)

	fmt.Println("Server running on port 8080")

	// Start the HTTP server
	http.ListenAndServe(":8080", nil)
}
