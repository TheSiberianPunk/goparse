package consumer

import (
	"context"
	"testing"

	"github.com/TheSiberianPunk/goparse/internal/converter"
	"github.com/TheSiberianPunk/goparse/internal/models"
)

type fakeStorage struct{}

func (f *fakeStorage) CreateBook(context.Context, *models.Book) error {
	return nil
}
func (f *fakeStorage) GetBook(context.Context, string) (*models.Book, error) {
	return nil, nil
}
func (f *fakeStorage) UpdateTaskStatus(context.Context, string, string, string) error {
	return nil
}

type fakeCache struct{}

func (f *fakeCache) SetBook(context.Context, *models.Book) error {
	return nil
}
func (f *fakeCache) GetBook(context.Context, string) (*models.Book, error) {
	return nil, nil
}

func TestHandleMessage_BadJSON(t *testing.T) {
	handleMessage(context.Background(), []byte("not-json"), nil)
}

func TestHandleMessage_OK(t *testing.T) {
	service := converter.New(&fakeStorage{}, &fakeCache{})
	handleMessage(context.Background(), []byte(`{"task_id":"1","url":"http://x"}`), service)
}
