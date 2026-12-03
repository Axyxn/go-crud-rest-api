package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetTasksHandler(t *testing.T) {

	// Establishes a database connection for the test.
	if err := connectDB(); err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	// Closes the database connection after the test finishes.
	t.Cleanup(func() {
		db.Close()
	})
	// Creates a test HTTP request.
	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)

	// Creates a response recorder to capture the handler's response.
	rec := httptest.NewRecorder()

	// Calls the actual GET handler.
	getTasksHandler(rec, req)

	// Checks whether the handler returned HTTP 200.
	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	// Checks whether the response uses JSON.
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Expected application/json, got %s",
			rec.Header().Get("Content-Type"))
	}
}
