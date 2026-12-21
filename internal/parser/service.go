package parser

import (
	"context"

	"github.com/TheSiberianPunk/goparse/internal/models"
	"github.com/google/uuid"
)

type Storage interface {
	CreateTask(ctx context.Context, task *models.Task) error
	GetTask(ctx context.Context, id string) (*models.Task, error)
}

type Producer interface {
	PublishTask(ctx context.Context, taskID, url string) error
}

type Service struct {
	storage  Storage
	producer Producer
}

func New(storage Storage, producer Producer) *Service {
	return &Service{storage: storage, producer: producer}
}

// затычка парсинга
func (s *Service) ParseBook(ctx context.Context, url string) (*models.Task, error) {
	task := &models.Task{
		TaskID: uuid.NewString(),
		URL:    url,
		Status: "pending",
	}

	if err := s.storage.CreateTask(ctx, task); err != nil {
		return nil, err
	}
	if err := s.producer.PublishTask(ctx, task.TaskID, task.URL); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *Service) GetTask(ctx context.Context, id string) (*models.Task, error) {
	return s.storage.GetTask(ctx, id)
}
