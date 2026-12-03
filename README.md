# Go CRUD REST API

A RESTful API built using Go and PostgreSQL that supports
creating, retrieving, updating, and deleting tasks.

## Features

- Create, retrieve, update, and delete tasks.
- RESTful API endpoints using Go's standard net/http package.
- PostgreSQL database integration.
- JSON request and response handling.
- Request body validation.
- Proper HTTP status codes and error handling.
- Database connection pooling.
- Environment-based configuration for database credentials.

## Technologies Used

- **Go:** Backend programming language.
- **net/http:** Standard Go package for building HTTP servers and handling API requests.
- **PostgreSQL:** Relational database for persistent task storage.
- **pgx:** PostgreSQL driver and connection pool for Go.
- **godotenv:** Loads environment variables from a `.env` file.
- **Git & GitHub:** Version control and source code hosting.

## Project Structure

```text
go-crud-api/
├── .env.example
├── .gitignore
├── database.go
├── handlers.go
├── main.go
├── models.go
├── response.go
├── validation.go
├── go.mod
├── go.sum
└── README.md
```

### File Responsibilities

- **main.go:** Application entry point and HTTP route registration.
- **database.go:** PostgreSQL connection pool initialization.
- **models.go:** Defines the Task data structure.
- **handlers.go:** Handles incoming API requests and database operations.
- **validation.go:** Validates incoming task data.
- **response.go:** Handles JSON error responses.
- **go.mod:** Manages Go module dependencies.
- **go.sum:** Records dependency checksums.
- **.env.example:** Provides a sample database configuration.
- **.gitignore:** Excludes sensitive and unnecessary files from Git.

## Database Setup

This project uses PostgreSQL for persistent task storage.

### 1. Create the Database

Connect to PostgreSQL and execute:

```sql
CREATE DATABASE go_crud_api;
```

### 2. Connect to the Database

```sql
\c go_crud_api
```

### 3. Create the Tasks Table

Execute the following SQL statement:

```sql
CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    completed BOOLEAN DEFAULT FALSE
);
```

## Environment Configuration

Create a `.env` file in the project root directory.

Add your PostgreSQL connection string:

```env
DATABASE_URL=postgres://postgres:YOUR_PASSWORD@localhost:5432/go_crud_api
```

Replace `YOUR_PASSWORD` with your PostgreSQL password.

The application uses `godotenv` to load environment variables from this file.

**Note:** Never commit your `.env` file or expose database credentials publicly. The `.env.example` file provides a sample configuration.

## Installation and Execution

### 1. Clone the Repository

```bash
git clone https://github.com/Axyxn/go-crud-rest-api.git
cd go-crud-rest-api
```

### 2. Install Dependencies

```bash
go mod tidy
```

### 3. Configure Environment Variables

Create your `.env` file as described in the Environment Configuration section.

### 4. Run the Application

```bash
go run .
```

The server starts at:

```text
http://localhost:8080
```

## API Endpoints

Base URL: `http://localhost:8080`

### 1. Create a Task

**POST** `/tasks`

Creates a new task.

Request body:

```json
{
  "title": "Learn Go",
  "description": "Build a CRUD REST API",
  "completed": false
}
```

Response: `201 Created`

```json
{
  "id": 1,
  "title": "Learn Go",
  "description": "Build a CRUD REST API",
  "completed": false
}
```

### 2. Retrieve All Tasks

**GET** `/tasks`

Retrieves all tasks stored in the database.

Response: `200 OK`

```json
[
  {
    "id": 1,
    "title": "Learn Go",
    "description": "Build a CRUD REST API",
    "completed": false
  }
]
```

### 3. Retrieve a Single Task

**GET** `/tasks/{id}`

Retrieves a task using its ID.

Example: `GET /tasks/1`

Response: `200 OK`

```json
{
  "id": 1,
  "title": "Learn Go",
  "description": "Build a CRUD REST API",
  "completed": false
}
```

### 4. Update a Task

**PUT** `/tasks/{id}`

Updates an existing task using its ID.

Example: `PUT /tasks/1`

Request body:

```json
{
  "title": "Learn Go",
  "description": "Build a PostgreSQL-backed REST API",
  "completed": true
}
```

Response: `200 OK`

```json
{
  "id": 1,
  "title": "Learn Go",
  "description": "Build a PostgreSQL-backed REST API",
  "completed": true
}
```

### 5. Delete a Task

**DELETE** `/tasks/{id}`

Deletes a task using its ID.

Example: `DELETE /tasks/1`

Response: `204 No Content`

## HTTP Status Codes

| Status Code               | Description                                      |
| ------------------------- | ------------------------------------------------ |
| 200 OK                    | Request completed successfully.                  |
| 201 Created               | Task successfully created.                       |
| 204 No Content            | Task successfully deleted.                       |
| 400 Bad Request           | Invalid request data or task ID.                 |
| 404 Not Found             | Requested task does not exist.                   |
| 413 Content Too Large     | Request body exceeds the size limit.             |
| 500 Internal Server Error | An unexpected server or database error occurred. |
