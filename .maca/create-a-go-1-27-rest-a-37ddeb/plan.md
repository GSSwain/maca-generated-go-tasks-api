# Implementation Plan: Go 1.27 REST API Task Manager

This plan outlines the steps to build a production-ready, thread-safe REST API for task management using the Go standard library (`net/http`). The project follows a flat structure as requested.

## Project Structure
```text
.
├── .gitignore
├── go.mod
├── Makefile
├── main.go          # Entry point and router configuration
├── models.go       # Data structures and JSON validation
├── store.go        # Thread-safe in-memory storage logic
├── handlers.go     # HTTP handler implementations
└── main_test.go    # Unit tests for handlers and store
```

## Implementation Steps

### Phase 1: Project Initialization
1.  **Initialize Go Module**: Create the `go.mod` file to define the module path and specify Go version 1.27.5.
2.  **Configure Environment**: Create a `.gitignore` file to exclude binary files and standard Go build artifacts.
3.  **Build Automation**: Create a `Makefile` to standardize `build`, `test`, and `lint` commands.

### Phase 2: Domain Modeling & Storage
4.  **Define Data Models**: Create `models.go` to define the `Task` struct. Include JSON tags and a validation method to ensure required fields (e.g., Title, Description) are present.
5.  **Implement In-Memory Store**: Create `store.go` to manage the task collection.
    *   Use a `map[string]Task` for $O(1)$ lookups.
    *   Implement a `sync.RWMutex` to ensure thread safety for concurrent requests.
    *   Provide methods for `Create`, `Get`, `Update`, `Delete`, and `List`.

### Phase 3: Handler Implementation
6.  **Develop HTTP Handlers**: Create `handlers.go` to process incoming requests.
    *   `HealthCheck`: Return a simple 200 OK.
    *   `ListTasks`: Fetch all tasks from the store.
    *   `CreateTask`: Decode JSON, validate the model, and save to the store.
    *   `GetTask`: Fetch a single task by ID.
    *   `UpdateTask`: Update an existing task's fields.
    *   `DeleteTask`: Remove a task from the store.
    *   Implement proper HTTP status codes (200, 201, 400, 404, 500).

### Phase 4: Routing & Server Setup
7.  **Wire up Router**: In `main.go`, initialize the `http.ServeMux`.
    *   Register all routes defined in the requirements.
    *   Implement a simple path parsing logic (since `net/http` standard mux handles paths like `/tasks/` but requires manual ID extraction or `Request.PathValue` in newer Go versions).
8.  **Start Server**: Configure the `http.ListenAndServe` call with a specified port (e.g., `:8080`).

### Phase 5: Testing & Validation
9.  **Unit Testing**: Create `main_test.go`.
    *   Write tests for the `Store` methods to ensure thread safety and correct data persistence.
    *   Write table-driven tests for the HTTP handlers using `net/http/httptest`.
    *   Verify JSON validation logic for various edge cases (missing fields, empty strings).

---

## File Manifest

| File | Status | Description |
| :--- | :--- | :--- |
| `go.mod` | [NEW] | Module definition (Go 1.27.5). |
| `.gitignore` | [NEW] | Standard Go ignore patterns. |
| `Makefile` | [NEW] | Build, test, and lint targets. |
| `models.go` | [NEW] | `Task` struct and validation logic. |
| `store.go` | [NEW] | Thread-safe `TaskStore` implementation. |
| `handlers.go` | [NEW] | HTTP handler functions. |
| `main.go` | [NEW] | Router setup and server entry point. |
| `main_test.go` | [NEW] | Unit tests for logic and handlers. |

## Build & Test Commands
- **Build**: `make build` (runs `go build -o bin/app ./main.go`)
- **Test**: `make test` (runs `go test ./... -cover`)
- **Lint**: `make lint` (runs `golangci-lint run`)