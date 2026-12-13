package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrNotFound   = errors.New("task not found")
	ErrInvalid    = errors.New("invalid task")
	ErrEmptyTitle = errors.New("title is required")
)

// Task is a domain entity (innermost onion layer).
type Task struct {
	ID        string
	Title     string
	Done      bool
	CreatedAt time.Time
}

func NewTask(id, title string, now time.Time) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, ErrEmptyTitle
	}
	if id == "" {
		return Task{}, ErrInvalid
	}
	return Task{
		ID:        id,
		Title:     title,
		Done:      false,
		CreatedAt: now.UTC(),
	}, nil
}

func (t *Task) Complete() {
	t.Done = true
}

// TaskRepository is a port defined by the domain; adapters implement it.
type TaskRepository interface {
	Save(task Task) error
	FindByID(id string) (Task, error)
	List() ([]Task, error)
}
