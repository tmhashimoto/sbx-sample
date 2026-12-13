package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/tmhashimoto/sbx-sample/internal/application"
	"github.com/tmhashimoto/sbx-sample/internal/domain"
)

type Handlers struct {
	tasks *application.TaskService
}

func NewHandlers(tasks *application.TaskService) *Handlers {
	return &Handlers{tasks: tasks}
}

type taskDTO struct {
	ID        string    `json:"id" doc:"Task ID"`
	Title     string    `json:"title" doc:"Task title"`
	Done      bool      `json:"done" doc:"Whether the task is complete"`
	CreatedAt time.Time `json:"created_at" doc:"Creation time (UTC)"`
}

func toDTO(task domain.Task) taskDTO {
	return taskDTO{
		ID:        task.ID,
		Title:     task.Title,
		Done:      task.Done,
		CreatedAt: task.CreatedAt,
	}
}

type createTaskRequest struct {
	Body struct {
		Title string `json:"title" minLength:"1" doc:"Task title"`
	}
}

type taskResponse struct {
	Body taskDTO
}

type listTasksResponse struct {
	Body struct {
		Items []taskDTO `json:"items"`
	}
}

type taskIDInput struct {
	ID string `path:"id" doc:"Task ID"`
}

func (h *Handlers) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "create-task",
		Method:      http.MethodPost,
		Path:        "/tasks",
		Summary:     "Create a task",
		Tags:        []string{"Tasks"},
	}, h.createTask)

	huma.Register(api, huma.Operation{
		OperationID: "list-tasks",
		Method:      http.MethodGet,
		Path:        "/tasks",
		Summary:     "List tasks",
		Tags:        []string{"Tasks"},
	}, h.listTasks)

	huma.Register(api, huma.Operation{
		OperationID: "get-task",
		Method:      http.MethodGet,
		Path:        "/tasks/{id}",
		Summary:     "Get a task",
		Tags:        []string{"Tasks"},
	}, h.getTask)

	huma.Register(api, huma.Operation{
		OperationID: "complete-task",
		Method:      http.MethodPost,
		Path:        "/tasks/{id}/complete",
		Summary:     "Mark a task complete",
		Tags:        []string{"Tasks"},
	}, h.completeTask)
}

func (h *Handlers) createTask(ctx context.Context, input *createTaskRequest) (*taskResponse, error) {
	task, err := h.tasks.Create(application.CreateTaskInput{Title: input.Body.Title})
	if err != nil {
		return nil, mapError(err)
	}
	return &taskResponse{Body: toDTO(task)}, nil
}

func (h *Handlers) listTasks(ctx context.Context, _ *struct{}) (*listTasksResponse, error) {
	tasks, err := h.tasks.List()
	if err != nil {
		return nil, mapError(err)
	}
	items := make([]taskDTO, 0, len(tasks))
	for _, task := range tasks {
		items = append(items, toDTO(task))
	}
	resp := &listTasksResponse{}
	resp.Body.Items = items
	return resp, nil
}

func (h *Handlers) getTask(ctx context.Context, input *taskIDInput) (*taskResponse, error) {
	task, err := h.tasks.Get(input.ID)
	if err != nil {
		return nil, mapError(err)
	}
	return &taskResponse{Body: toDTO(task)}, nil
}

func (h *Handlers) completeTask(ctx context.Context, input *taskIDInput) (*taskResponse, error) {
	task, err := h.tasks.Complete(input.ID)
	if err != nil {
		return nil, mapError(err)
	}
	return &taskResponse{Body: toDTO(task)}, nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return huma.Error404NotFound("task not found")
	case errors.Is(err, domain.ErrEmptyTitle), errors.Is(err, domain.ErrInvalid):
		return huma.Error400BadRequest(err.Error())
	default:
		return err
	}
}
