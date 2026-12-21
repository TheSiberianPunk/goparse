package converter

import (
	"context"

	"github.com/TheSiberianPunk/goparse/internal/models"
	"github.com/google/uuid"
)

type Storage interface {
	CreateBook(ctx context.Context, b *models.Book) error
	GetBook(ctx context.Context, id string) (*models.Book, error)
	UpdateTaskStatus(ctx context.Context, taskID, status, bookID string) error
}

type Cache interface {
	SetBook(ctx context.Context, b *models.Book) error
	GetBook(ctx context.Context, id string) (*models.Book, error)
}

type Service struct {
	storage Storage
	cache   Cache
}

func New(storage Storage, cache Cache) *Service {
	return &Service{storage: storage, cache: cache}
}

// затычка генерации книги
func (s *Service) HandleTask(ctx context.Context, taskID, url string) error {
	book := &models.Book{
		BookID:   uuid.NewString(),
		TaskID:   taskID,
		URL:      url,
		Title:    "заглушка книги " + url,
		EPUBPath: "/books/" + uuid.NewString() + ".epub",
	}
	if err := s.storage.CreateBook(ctx, book); err != nil {
		return err
	}
	if err := s.storage.UpdateTaskStatus(ctx, taskID, "done", book.BookID); err != nil {
		return err
	}
	_ = s.cache.SetBook(ctx, book)
	return nil
}

func (s *Service) GetBook(ctx context.Context, id string) (*models.Book, error) {
	if b, err := s.cache.GetBook(ctx, id); err == nil && b != nil {
		return b, nil
	}
	return s.storage.GetBook(ctx, id)
}
