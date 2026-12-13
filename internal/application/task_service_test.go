package application_test

import (
	"testing"

	"github.com/tmhashimoto/sbx-sample/internal/application"
	"github.com/tmhashimoto/sbx-sample/internal/domain"
	"github.com/tmhashimoto/sbx-sample/internal/infrastructure/memory"
)

func TestCreateAndComplete(t *testing.T) {
	repo := memory.NewTaskRepository()
	svc := application.NewTaskService(repo)

	created, err := svc.Create(application.CreateTaskInput{Title: "write tests"})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == "" {
		t.Fatal("expected id")
	}

	got, err := svc.Get(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "write tests" {
		t.Fatalf("title = %q", got.Title)
	}

	done, err := svc.Complete(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !done.Done {
		t.Fatal("expected completed task")
	}
}

func TestGetMissing(t *testing.T) {
	svc := application.NewTaskService(memory.NewTaskRepository())
	_, err := svc.Get("missing")
	if err != domain.ErrNotFound {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}
