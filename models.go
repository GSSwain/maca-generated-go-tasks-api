package main

import (
	"errors"
	"strings"
)

// Task represents a single unit of work in the system.
type Task struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

// Validate checks if the required fields of the Task are populated.
// It returns an error if Title or Description is empty or only whitespace.
func (t *Task) Validate() error {
	if strings.TrimSpace(t.Title) == "" {
		return errors.New("title is required")
	}
	if strings.TrimSpace(t.Description) == "" {
		return errors.New("description is required")
	}
	return nil
}