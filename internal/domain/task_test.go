package domain_test

import (
	"testing"
	"time"

	"github.com/tmhashimoto/sbx-sample/internal/domain"
)

func TestNewTask(t *testing.T) {
	task, err := domain.NewTask("1", "  buy milk ", time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Title != "buy milk" {
		t.Fatalf("title = %q", task.Title)
	}
	if task.Done {
		t.Fatal("new task should not be done")
	}
}

func TestNewTaskEmptyTitle(t *testing.T) {
	_, err := domain.NewTask("1", "   ", time.Now())
	if err != domain.ErrEmptyTitle {
		t.Fatalf("got %v, want ErrEmptyTitle", err)
	}
}

func TestComplete(t *testing.T) {
	task, err := domain.NewTask("1", "ship it", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	task.Complete()
	if !task.Done {
		t.Fatal("expected done")
	}
}
