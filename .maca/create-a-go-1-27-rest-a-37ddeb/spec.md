# Technical Specification: Go 1.27 REST API Task Manager

This document specifies the technical requirements, architecture, and implementation plan for a thread-safe REST API built with the Go standard library (`net/http`). The project follows a flat directory structure and utilizes Go 1.27.5 features.

## Public Interfaces & Integration Contracts

The following interfaces and structures define the contracts between the storage layer, the domain models, and the HTTP handlers.

### Domain Models (`models.go`)
- **`Task` Struct**:
    - `ID` (string) `json:"id"`
    - `Title` (string) `json:"title"`
    - `Description` (string) `json:"description"`
    - `Completed` (bool) `json:"completed"`
- **`Validate()` Method**:
    - Signature: `func (t *Task) Validate() error`
    - Returns: `error` if `Title` or `Description` are empty.

### Storage Layer (`store.go`)
- **`TaskStore` Struct**:
    - Internal state: `map[string]Task`
    - Synchronization: `sync.RWMutex`
- **Methods**:
    - `Create(task Task) error`: Adds a task to the store.
    - `Get(id string) (Task, error)`: Retrieves a task by ID.
    - `Update(id string, task Task) error`: Updates an existing task.
    - `Delete(id string) error`: Removes a task from the store.
    - `List() ([]Task, error)`: Returns all tasks in the store.

### HTTP Handlers (`handlers.go`)
- **`RegisterRoutes(mux *http.ServeMux, store *TaskStore)`**:
    - Registers all routes to the provided `http.ServeMux`.
- **Handler Signatures**:
    - `HealthCheck(w http.ResponseWriter, r *http.Request)`
    - `ListTasks(w http.ResponseWriter, r *http.Request)`
    - `CreateTask(w http.ResponseWriter, r *http.Request)`
    - `GetTask(w http.ResponseWriter, r *http.Request)`
    - `UpdateTask(w http.ResponseWriter, r *http.Request)`
    - `DeleteTask(w http.ResponseWriter, r *http.Request)`

## Implementation Tasks

- **T1**: Project Scaffolding [COMPLEXITY: SIMPLE] [DEPENDS: none] [FILES: go.mod, .gitignore, Makefile]
  Initialize the Go module with version 1.27.5, create a `.gitignore` for binaries, and define `build`, `test`, and `lint` targets in the `Makefile`.

- **T2**: Domain Models [COMPLEXITY: SIMPLE] [DEPENDS: T1] [FILES: models.go]
  Define the `Task` struct with JSON tags and implement the `Validate()` method to check for required fields.

- **T3**: Model Unit Tests [COMPLEXITY: SIMPLE] [DEPENDS: T2] [FILES: main_test.go]
  Implement table-driven tests for the `Task.Validate()` method to ensure correct error handling for missing fields.

- **T4**: Thread-Safe Store [COMPLEXITY: MEDIUM] [DEPENDS: T3] [FILES: store.go]
  Implement the `TaskStore` struct using a `map[string]Task` and `sync.RWMutex`. Implement `Create`, `Get`, `Update`, `Delete`, and `List` methods.

- **T5**: Store Unit Tests [COMPLEXITY: SIMPLE] [DEPENDS: T4] [FILES: main_test.go]
  Implement unit tests for `TaskStore` methods to verify CRUD operations and thread safety.

- **T6**: HTTP Handlers [COMPLEXITY: MEDIUM] [DEPENDS: T5] [FILES: handlers.go]
  Implement all HTTP handler functions. Use `json.NewDecoder` for requests and `json.NewEncoder` for responses. Ensure proper HTTP status codes (200, 201, 400, 404, 500).

- **T7**: Handler Integration Tests [COMPLEXITY: SIMPLE] [DEPENDS: T6] [FILES: main_test.go]
  Use `net/http/httptest` to verify that handlers correctly interact with the `TaskStore` and return expected JSON payloads and status codes.

- **T8**: Router & Server Setup [COMPLEXITY: SIMPLE] [DEPENDS: T7] [FILES: main.go]
  Initialize `http.ServeMux`, register routes using Go 1.27.5 `r.PathValue("id")` patterns, and start the server on port `:8080`.

## Technical Requirements & Constraints

### Concurrency & Thread Safety
- The `TaskStore` must use `sync.RWMutex`.
- `RLock()` must be used for `Get` and `List` operations.
- `Lock()` must be used for `Create`, `Update`, and `Delete` operations.

### Routing (Go 1.27.5)
- Use the enhanced `http.ServeMux` patterns.
- Route definitions:
    - `GET /health`
    - `GET /tasks`
    - `POST /tasks`
    - `GET /tasks/{id}`
    - `PUT /tasks/{id}`
    - `DELETE /tasks/{id}`
- Extract the `id` parameter using `r.PathValue("id")`.

### JSON Validation
- Validation must occur immediately after decoding the request body in the `CreateTask` and `UpdateTask` handlers.
- If validation fails, return a `400 Bad Request` with a JSON error message.

### Error Handling
- Internal errors (e.g., store failures) should return `500 Internal Server Error`.
- Missing resources (e.g., `GetTask` for a non-existent ID) must return `404 Not Found`.

## Automated Testing Specification

- **Unit Tests**: Every method in `models.go` and `store.go` must have corresponding unit tests in `main_test.go`.
- **Integration Tests**: Handlers must be tested using `httptest.NewRecorder()` and `httptest.NewRequest()`.
- **Coverage**: The `make test` command must execute `go test ./... -cover` to ensure high code coverage.
- **Validation**: Tests must include:
    - Valid/Invalid JSON payloads.
    - Concurrent access to the store (multiple goroutines reading/writing).
    - Correct path parameter extraction for `/tasks/{id}`.