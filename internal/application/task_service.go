package application

import (
	"time"

	"github.com/google/uuid"
	"github.com/tmhashimoto/sbx-sample/internal/domain"
)

// TaskService is the application/use-case layer.
type TaskService struct {
	repo domain.TaskRepository
	now  func() time.Time
}

func NewTaskService(repo domain.TaskRepository) *TaskService {
	return &TaskService{
		repo: repo,
		now:  time.Now,
	}
}

type CreateTaskInput struct {
	Title string
}

func (s *TaskService) Create(input CreateTaskInput) (domain.Task, error) {
	task, err := domain.NewTask(uuid.NewString(), input.Title, s.now())
	if err != nil {
		return domain.Task{}, err
	}
	if err := s.repo.Save(task); err != nil {
		return domain.Task{}, err
	}
	return task, nil
}

func (s *TaskService) Get(id string) (domain.Task, error) {
	return s.repo.FindByID(id)
}

func (s *TaskService) List() ([]domain.Task, error) {
	return s.repo.List()
}

func (s *TaskService) Complete(id string) (domain.Task, error) {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return domain.Task{}, err
	}
	task.Complete()
	if err := s.repo.Save(task); err != nil {
		return domain.Task{}, err
	}
	return task, nil
}
