package converter

import (
	"context"

	"github.com/TheSiberianPunk/goparse/internal/models"
	"github.com/google/uuid"
)

// это для постгри
type Storage interface {
	CreateBook(ctx context.Context, b *models.Book) error
	GetBook(ctx context.Context, id string) (*models.Book, error)
	UpdateTaskStatus(ctx context.Context, taskID, status, bookID string) error
}

type Cache interface {
	SetBook(ctx context.Context, b *models.Book) error
	GetBook(ctx context.Context, id string) (*models.Book, error)
}

// так можно фейки засунуть в тестах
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
	//типа создаем книгу
	if err := s.storage.CreateBook(ctx, book); err != nil {
		return err
	}
	//типа завершили создание книги
	if err := s.storage.UpdateTaskStatus(ctx, taskID, "done", book.BookID); err != nil {
		return err
	}
	//кэшируем
	_ = s.cache.SetBook(ctx, book)
	return nil
}

// если есть в кэше то даем из кэша, иначе из постгри
func (s *Service) GetBook(ctx context.Context, id string) (*models.Book, error) {
	if b, err := s.cache.GetBook(ctx, id); err == nil && b != nil {
		return b, nil
	}
	return s.storage.GetBook(ctx, id)
}
