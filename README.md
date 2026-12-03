# Go CRUD REST API

A RESTful API built using **Go** and **PostgreSQL** to create, retrieve, update, and delete tasks.

\<p align="left">
&#x20; \<img src="[https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white)" alt="Go">
&#x20; \<img src="[https://img.shields.io/badge/PostgreSQL-4169E1?style=flat-square&logo=postgresql&logoColor=white](https://img.shields.io/badge/PostgreSQL-4169E1?style=flat-square&logo=postgresql&logoColor=white)" alt="PostgreSQL">
&#x20; \<img src="[https://img.shields.io/badge/REST%20API-0D1117?style=flat-square](https://img.shields.io/badge/REST%20API-0D1117?style=flat-square)" alt="REST API">
\</p>

---

## Overview

This project is a backend REST API developed with Go's standard `net/http` package and PostgreSQL for persistent data storage.

It implements the fundamental CRUD (Create, Read, Update, Delete) operations through HTTP endpoints, with JSON-based request and response handling, input validation, and appropriate HTTP status codes.

The project focuses on understanding how a REST API works, handling HTTP requests, interacting with a relational database, and organizing a backend application using Go.

## Features

- **CRUD Operations:** Create, retrieve, update, and delete tasks.
- **RESTful Routing:** HTTP endpoints implemented using Go's standard `net/http` package.
- **PostgreSQL Integration:** Persistent storage for task records.
- **JSON Handling:** Decodes incoming JSON requests and encodes API responses.
- **Input Validation:** Validates incoming task data.
- **Error Handling:** Returns appropriate HTTP status codes and error responses.
- **Database Connection Pooling:** Uses `pgxpool` for PostgreSQL connections.
- **Environment Configuration:** Loads database credentials through environment variables.

## Technologies Used

| Technology       | Purpose                                          |
| ---------------- | ------------------------------------------------ |
| **Go**           | Backend programming language.                    |
| **net/http**     | Handles HTTP requests and builds the API server. |
| **PostgreSQL**   | Relational database for persistent storage.      |
| **pgx**          | PostgreSQL driver and connection pool for Go.    |
| **godotenv**     | Loads environment variables from a `.env` file.  |
| **Git & GitHub** | Version control and source code hosting.         |

## Project Structure

```text
go-crud-rest-api/
│
├── docs/
│   └── assets/
│       ├── api-response.svg
│       ├── crud-demo.gif
│       └── main-code.svg
│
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

| File            | Responsibility                                         |
| --------------- | ------------------------------------------------------ |
| `main.go`       | Application entry point and HTTP route registration.   |
| `database.go`   | PostgreSQL connection pool initialization.             |
| `models.go`     | Defines the Task data structure.                       |
| `handlers.go`   | Handles incoming API requests and database operations. |
| `validation.go` | Validates incoming task data.                          |
| `response.go`   | Handles JSON error responses.                          |
| `go.mod`        | Manages Go module dependencies.                        |
| `go.sum`        | Records dependency checksums.                          |
| `.env.example`  | Provides a sample database configuration.              |
| `.gitignore`    | Excludes sensitive and unnecessary files from Git.     |

## Getting Started

Follow these steps to set up and run the project locally.

### Prerequisites

Make sure you have the following installed:

- [Go](https://go.dev/dl/)
- [PostgreSQL](https://www.postgresql.org/download/)
- [Git](https://git-scm.com/)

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

> **Note:** Never commit your `.env` file or expose database credentials publicly. The `.env.example` file provides a sample configuration.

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

Create your `.env` file as described in the [Environment Configuration](#environment-configuration) section.

### 4. Run the Application

```bash
go run .
```

The server starts at:

```text
http://localhost:8080
```

---

## API Documentation

**Base URL:** `http://localhost:8080`

### API Endpoints

| Method   | Endpoint      | Description              |
| -------- | ------------- | ------------------------ |
| `POST`   | `/tasks`      | Create a new task.       |
| `GET`    | `/tasks`      | Retrieve all tasks.      |
| `GET`    | `/tasks/{id}` | Retrieve a single task.  |
| `PUT`    | `/tasks/{id}` | Update an existing task. |
| `DELETE` | `/tasks/{id}` | Delete a task.           |

### 1. Create a Task

**POST** `/tasks`

Creates a new task.

**Request Body**

```json
{
  "title": "Learn Go",
  "description": "Build a CRUD REST API",
  "completed": false
}
```

**Response — `201 Created`**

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

**Response — `200 OK`**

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

**Example:** `GET /tasks/1`

**Response — `200 OK`**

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

**Example:** `PUT /tasks/1`

**Request Body**

```json
{
  "title": "Learn Go",
  "description": "Build a PostgreSQL-backed REST API",
  "completed": true
}
```

**Response — `200 OK`**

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

**Example:** `DELETE /tasks/1`

**Response — `204 No Content`**

The task is successfully deleted. No response body is returned.

## HTTP Status Codes

| Status Code                 | Description                                      |
| --------------------------- | ------------------------------------------------ |
| `200 OK`                    | Request completed successfully.                  |
| `201 Created`               | Task successfully created.                       |
| `204 No Content`            | Task successfully deleted.                       |
| `400 Bad Request`           | Invalid request data or task ID.                 |
| `404 Not Found`             | Requested task does not exist.                   |
| `413 Content Too Large`     | Request body exceeds the size limit.             |
| `500 Internal Server Error` | An unexpected server or database error occurred. |

---

## Demo

The following demonstration shows the API performing the complete CRUD workflow: creating a task, retrieving it, updating it, and deleting it.

\<p align="center"> \<img src="docs/assets/crud-demo.gif" width="100%" alt="Go CRUD REST API demonstration"> \</p>

## Implementation

### Main Go Implementation

The following screenshot highlights the Go implementation behind the API.

\<p align="center">
&#x20; \<img src="docs/assets/main-code.svg" width="100%" alt="Go source code implementation">
\</p>

### API Response

An example of the API response returned by the running application.

\<p align="center">
&#x20; \<img src="docs/assets/api-response.svg" width="100%" alt="API response displayed in the terminal">
\</p>

---

\<p align="center">
&#x20; Built with Go and PostgreSQL.
\</p>
