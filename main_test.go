package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// TestTask_Validate tests the validation logic for the Task model.
func TestTask_Validate(t *testing.T) {
	tests := []struct {
		name    string
		task    Task
		wantErr bool
	}{
		{"Valid Task", Task{ID: "1", Title: "Test", Description: "Desc"}, false},
		{"Empty Title", Task{ID: "1", Title: "", Description: "Desc"}, true},
		{"Whitespace Title", Task{ID: "1", Title: "  ", Description: "Desc"}, true},
		{"Empty Description", Task{ID: "1", Title: "Test", Description: ""}, true},
		{"Whitespace Description", Task{ID: "1", Title: "Test", Description: "  "}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.task.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestTaskStore_CRUD tests the thread-safe in-memory store operations.
func TestTaskStore_CRUD(t *testing.T) {
	store := NewTaskStore()

	// Test Create
	task := Task{ID: "1", Title: "Task 1", Description: "Desc 1"}
	if err := store.Create(task); err != nil {
		t.Fatalf("Failed to create task: %v", err)
	}

	// Test Duplicate Create
	if err := store.Create(task); err == nil {
		t.Error("Expected error for duplicate ID, got nil")
	}

	// Test Get
	got, err := store.Get("1")
	if err != nil {
		t.Errorf("Failed to get task: %v", err)
	}
	if got.Title != "Task 1" {
		t.Errorf("Expected Title 'Task 1', got '%s'", got.Title)
	}

	// Test Update
	updatedTask := Task{ID: "1", Title: "Updated", Description: "Updated Desc"}
	if err := store.Update("1", updatedTask); err != nil {
		t.Errorf("Failed to update task: %v", err)
	}
	got, _ = store.Get("1")
	if got.Title != "Updated" {
		t.Errorf("Expected Title 'Updated', got '%s'", got.Title)
	}

	// Test List
	tasks, _ := store.List()
	if len(tasks) != 1 {
		t.Errorf("Expected list size 1, got %d", len(tasks))
	}

	// Test Delete
	if err := store.Delete("1"); err != nil {
		t.Errorf("Failed to delete task: %v", err)
	}
	if _, err := store.Get("1"); err == nil {
		t.Error("Expected error for deleted task, got nil")
	}
}

// TestTaskStore_Concurrency tests the thread safety of the store.
func TestTaskStore_Concurrency(t *testing.T) {
	store := NewTaskStore()
	var wg sync.WaitGroup
	iterations := 100

	wg.Add(iterations)
	for i := 0; i < iterations; i++ {
		go func(n int) {
			defer wg.Done()
			id := fmt.Sprintf("task-%d", n)
			_ = store.Create(Task{ID: id, Title: "Title", Description: "Desc"})
			_, _ = store.Get(id)
			_ = store.Update(id, Task{ID: id, Title: "Updated", Description: "Desc"})
			_ = store.Delete(id)
		}(i)
	}
	wg.Wait()
}

// TestHandlers_Integration tests the HTTP handlers using httptest and the real mux.
func TestHandlers_Integration(t *testing.T) {
	store := NewTaskStore()
	h := NewHandler(store)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	tests := []struct {
		name           string
		method         string
		path           string
		body           string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "HealthCheck",
			method:         http.MethodGet,
			path:           "/health",
			body:           "",
			expectedStatus: http.StatusOK,
			expectedBody:   "OK",
		},
		{
			name:           "CreateTask_Success",
			method:         http.MethodPost,
			path:           "/tasks",
			body:           `{"id": "2", "title": "New Task", "description": "New Desc"}`,
			expectedStatus: http.StatusCreated,
			expectedBody:   `"id":"2"`,
		},
		{
			name:           "CreateTask_Invalid",
			method:         http.MethodPost,
			path:           "/tasks",
			body:           `{"id": "3", "title": "", "description": ""}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "title is required",
		},
		{
			name:           "GetTask_Success",
			method:         http.MethodGet,
			path:           "/tasks/2",
			body:           "",
			expectedStatus: http.StatusOK,
			expectedBody:   `"title":"New Task"`,
		},
		{
			name:           "GetTask_NotFound",
			method:         http.MethodGet,
			path:           "/tasks/999",
			body:           "",
			expectedStatus: http.StatusNotFound,
			expectedBody:   "Task not found",
		},
		{
			name:           "UpdateTask_Success",
			method:         http.MethodPut,
			path:           "/tasks/2",
			body:           `{"title": "Updated Title", "description": "Updated Desc"}`,
			expectedStatus: http.StatusOK,
			expectedBody:   `"title":"Updated Title"`,
		},
		{
			name:           "DeleteTask_Success",
			method:         http.MethodDelete,
			path:           "/tasks/2",
			body:           "",
			expectedStatus: http.StatusNoContent,
			expectedBody:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest(tt.method, tt.path, bytes.NewBufferString(tt.body))

			// The mux handles path parameters automatically. 
			// We just need to ensure the URL contains the ID.
			rr := httptest.NewRecorder()
			mux.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			if tt.expectedBody != "" {
				if !strings.Contains(rr.Body.String(), tt.expectedBody) {
					t.Errorf("Expected body to contain %q, got %q", tt.expectedBody, rr.Body.String())
				}
			}
		})
	}
}