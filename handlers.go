package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// homeHandler handles incoming HTTP requests
// w(ReponseWriter): used to send http responses to the client
// r(Request): contains information about the incoming HTTP request
func homeHandler(w http.ResponseWriter, r *http.Request) {

	// r.Method gives the http method used by the incoming request
	fmt.Println("HTTP Method:", r.Method)

	fmt.Fprintln(w, "Welcome to Go CRUD API!")
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Extracts the task ID from the URL and converts it into an integer.
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		sendErrorResponse(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	var task Task

	// Retrieves a single task from the PostgreSQL database.
	err = db.QueryRow(
		context.Background(),
		"SELECT id, title, description, completed FROM tasks WHERE id = $1",
		id,
	).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Completed,
	)

	// Checks whether the requested task exists.
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			sendErrorResponse(w, "Task not found", http.StatusNotFound)
			return
		}

		sendErrorResponse(w, "Failed to retrieve task", http.StatusInternalServerError)
		return
	}

	// Returns the retrieved task as JSON.
	w.Header().Set("Content-Type", "application/json")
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

	// Decodes the incoming JSON into the Task struct.
	if err := decoder.Decode(&task); err != nil {
		handleJSONError(w, err)
		return
	}

	// Ensures the request contains only one JSON object.
	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			sendErrorResponse(w, "Request must contain only one JSON object", http.StatusBadRequest)
		} else {
			handleJSONError(w, err)
		}
		return
	}

	// Validates the task before inserting it into the database.
	if err := validateTask(task); err != nil {
		sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Inserts the task into PostgreSQL and retrieves its generated ID.
	err := db.QueryRow(
		r.Context(),
		"INSERT INTO tasks (title, description, completed) VALUES ($1, $2, $3) RETURNING id",
		task.Title,
		task.Description,
		task.Completed,
	).Scan(&task.ID)

	if err != nil {
		sendErrorResponse(w, "Failed to create task", http.StatusInternalServerError)
		return
	}

	// Returns the newly created task with HTTP status 201.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

func getTasksHandler(w http.ResponseWriter, r *http.Request) {
	// Retrieves all tasks from the PostgreSQL database.
	rows, err := db.Query(context.Background(),
		"SELECT id, title, description, completed FROM tasks ORDER BY id")

	if err != nil {
		sendErrorResponse(w, "Failed to retrieve tasks", http.StatusInternalServerError)
		return
	}

	// Closes the database rows after processing.
	defer rows.Close()

	// Initializes an empty slice to store the retrieved tasks.
	taskList := make([]Task, 0)

	// Iterates through each database row.
	for rows.Next() {
		var task Task

		// Copies the current row's column values into the Task struct.
		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Completed,
		)

		if err != nil {
			sendErrorResponse(w, "Failed to read task data", http.StatusInternalServerError)
			return
		}

		taskList = append(taskList, task)
	}

	// Checks whether an error occurred while iterating through rows.
	if err := rows.Err(); err != nil {
		sendErrorResponse(w, "Failed to retrieve tasks", http.StatusInternalServerError)
		return
	}

	// Returns the retrieved tasks as JSON.
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(taskList)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Extracts the task ID from the URL.
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		sendErrorResponse(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	var task Task

	// Limits the incoming request body to 1 MB.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	// Decodes the incoming JSON into the Task struct.
	if err := decoder.Decode(&task); err != nil {
		handleJSONError(w, err)
		return
	}

	// Ensures the request contains only one JSON object.
	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			sendErrorResponse(w, "Request must contain only one JSON object", http.StatusBadRequest)
		} else {
			handleJSONError(w, err)
		}
		return
	}

	// Validates the updated task.
	if err := validateTask(task); err != nil {
		sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Updates the task in PostgreSQL.
	// The ID comes from the URL, not the request body.
	err = db.QueryRow(
		r.Context(),
		`UPDATE tasks
		 SET title = $1, description = $2, completed = $3
		 WHERE id = $4
		 RETURNING id`,
		task.Title,
		task.Description,
		task.Completed,
		id,
	).Scan(&task.ID)

	// Checks whether the task exists.
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			sendErrorResponse(w, "Task not found", http.StatusNotFound)
			return
		}

		sendErrorResponse(w, "Failed to update task", http.StatusInternalServerError)
		return
	}

	// Returns the updated task.
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Extracts the task ID from the URL.
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		sendErrorResponse(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	// Deletes the task from PostgreSQL.
	// RETURNING confirms that a matching task was deleted.
	err = db.QueryRow(
		r.Context(),
		"DELETE FROM tasks WHERE id = $1 RETURNING id",
		id,
	).Scan(&id)

	// Checks whether the task existed.
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			sendErrorResponse(w, "Task not found", http.StatusNotFound)
			return
		}

		sendErrorResponse(w, "Failed to delete task", http.StatusInternalServerError)
		return
	}

	// Returns HTTP 204 to indicate successful deletion.
	w.WriteHeader(http.StatusNoContent)
}
