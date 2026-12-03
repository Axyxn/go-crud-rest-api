package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http" // Go's standard library for http clients and servers
	"strconv"
	"strings"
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
		sendErrorResponse(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	// safely retrieves the task from the map
	mu.RLock()
	task, exists := tasks[id]
	mu.RUnlock()

	// checks whether the requested task exists
	if !exists {
		sendErrorResponse(w, "Task not found", http.StatusNotFound)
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

	// Limits the incoming request body to 1 MB.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	// Creates a JSON decoder for the incoming request body.
	decoder := json.NewDecoder(r.Body)

	// Rejects JSON fields that do not exist in the Task struct.
	decoder.DisallowUnknownFields()

	// Decodes the incoming JSON request body into the Task struct.
	err := decoder.Decode(&task)

	// Handles errors from the first JSON decode.
	if err != nil {
		handleJSONError(w, err)
		return
	}

	// Checks whether the request contains any additional JSON data.
	var extra interface{}
	err = decoder.Decode(&extra)

	// Only one JSON object is allowed in the request body.
	if err != io.EOF {
		if err == nil {
			sendErrorResponse(w, "Request must contain only one JSON object", http.StatusBadRequest)
		} else {
			handleJSONError(w, err)
		}
		return
	}

	// Validates the incoming task data.
	if err := validateTask(task); err != nil {
		sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Acquires an exclusive lock before modifying the tasks map.
	mu.Lock()

	// Assigns a unique ID to the new task.
	task.ID = nextID
	nextID++

	// Stores the task in the map using its ID as the key.
	tasks[task.ID] = task

	// Releases the lock after completing the map modification.
	mu.Unlock()

	// Sets the response content type to JSON.
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(task)
}

func getTasksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// RLock allows multiple handlers to read the map safely
	mu.RLock()
	defer mu.RUnlock()

	// declares an empty slice of task structs
	var taskList []Task

	// Iterates through all tasks stored in the map
	for _, task := range tasks {
		taskList = append(taskList, task)
	}

	// comverts the task slice into JSON and sends it to the client
	json.NewEncoder(w).Encode(taskList)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {

	// Extracts the task ID from the URL and converts it into an integer.
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		sendErrorResponse(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	// Holds the updated task data received from the client.
	var updatedTask Task

	// Limits the incoming request body to 1 MB.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	// Creates a JSON decoder for the incoming request body.
	decoder := json.NewDecoder(r.Body)

	// Rejects JSON fields that do not exist in the Task struct.
	decoder.DisallowUnknownFields()

	// Decodes the incoming JSON request body into the Task struct.
	err = decoder.Decode(&updatedTask)

	// Handles errors from the first JSON decode.
	if err != nil {
		handleJSONError(w, err)
		return
	}

	// Checks whether the request contains any additional JSON data.
	var extra interface{}
	err = decoder.Decode(&extra)

	// Only one JSON object is allowed in the request body.
	if err != io.EOF {
		if err == nil {
			sendErrorResponse(w, "Request must contain only one JSON object", http.StatusBadRequest)
		} else {
			handleJSONError(w, err)
		}
		return
	}

	// Validates the updated task data.
	if err := validateTask(updatedTask); err != nil {
		sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Acquires an exclusive lock before accessing and modifying the map.
	mu.Lock()
	defer mu.Unlock()

	// Checks whether the requested task exists.
	_, exists := tasks[id]

	if !exists {
		sendErrorResponse(w, "Task not found", http.StatusNotFound)
		return
	}

	// Preserves the original ID from the URL.
	updatedTask.ID = id

	// Replaces the existing task with the updated task.
	tasks[id] = updatedTask

	// Sets the response content type to JSON.
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(updatedTask)
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		sendErrorResponse(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	_, exists := tasks[id]

	if !exists {
		sendErrorResponse(w, "Task not found", http.StatusNotFound)
		return
	}

	// deletes the task from the map using its ID
	delete(tasks, id)

	// send http 204 no content to indicate successful deletion
	w.WriteHeader(http.StatusNoContent)
}

func validateTask(task Task) error {
	// checks whether the title is empty or contains only whitespace
	if strings.TrimSpace(task.Title) == "" {
		return errors.New("title is required")
	}

	return nil
}

func sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	// sets the response content type to json
	w.Header().Set("Content-Type", "application/json")

	// sets the http status code
	w.WriteHeader(statusCode)

	// sends the error message as JSON
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

func handleJSONError(w http.ResponseWriter, err error) {
	var maxBytesError *http.MaxBytesError

	if errors.As(err, &maxBytesError) {
		sendErrorResponse(w, "Request body too large", http.StatusRequestEntityTooLarge)
		return
	}

	sendErrorResponse(w, "Invalid JSON", http.StatusBadRequest)
}

func main() {
	// Register HTTP handlers
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/task", getTaskHandler)
	http.HandleFunc("/create-task", createTaskHandler)
	http.HandleFunc("GET /tasks", getTasksHandler)
	http.HandleFunc("GET /tasks/{id}", getTaskHandler)
	http.HandleFunc("POST /tasks", createTaskHandler)
	http.HandleFunc("PUT /tasks/{id}", updateTaskHandler)
	http.HandleFunc("DELETE /tasks/{id}", deleteTaskHandler)

	fmt.Println("Server running on port 8080")

	// Start the HTTP server
	http.ListenAndServe(":8080", nil)
}
