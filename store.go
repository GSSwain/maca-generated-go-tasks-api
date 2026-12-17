package main

import (
	"errors"
	"sync"
)

// TaskStore provides a thread-safe in-memory storage for Task objects.
type TaskStore struct {
	mu    sync.RWMutex
	tasks map[string]Task
}

// NewTaskStore initializes and returns a new TaskStore.
func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks: make(map[string]Task),
	}
}

// Create adds a new task to the store.
// Returns an error if the task ID already exists.
func (s *TaskStore) Create(task Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[task.ID]; exists {
		return errors.New("task with this ID already exists")
	}

	s.tasks[task.ID] = task
	return nil
}

// Get retrieves a task from the store by its ID.
// Returns an error if the task is not found.
func (s *TaskStore) Get(id string) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[id]
	if !exists {
		return Task{}, errors.New("task not found")
	}
	return task, nil
}

// Update modifies an existing task in the store.
// Returns an error if the task does not exist.
func (s *TaskStore) Update(id string, task Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return errors.New("task not found")
	}

	// Ensure the ID in the task object matches the ID provided in the path
	task.ID = id
	s.tasks[id] = task
	return nil
}

// Delete removes a task from the store.
// Returns an error if the task does not exist.
func (s *TaskStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return errors.New("task not found")
	}

	delete(s.tasks, id)
	return nil
}

// List returns all tasks currently in the store.
func (s *TaskStore) List() ([]Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}
	return tasks, nil
}