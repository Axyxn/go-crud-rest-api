package main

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
