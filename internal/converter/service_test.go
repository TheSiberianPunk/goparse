package converter

import (
	"context"
	"errors"
	"testing"

	"github.com/TheSiberianPunk/goparse/internal/models"
	"github.com/stretchr/testify/require"
)

type fakeStorage struct {
	createErr error
	updateErr error
	getBook   *models.Book
	getErr    error
}

func (f *fakeStorage) CreateBook(_ context.Context, _ *models.Book) error {
	return f.createErr
}
func (f *fakeStorage) GetBook(_ context.Context, _ string) (*models.Book, error) {
	return f.getBook, f.getErr
}

func (f *fakeStorage) UpdateTaskStatus(_ context.Context, _, _, _ string) error {
	return f.updateErr
}

type fakeCache struct {
	setErr  error
	getBook *models.Book
	getErr  error
}

func (f *fakeCache) SetBook(_ context.Context, _ *models.Book) error {
	return f.setErr
}
func (f *fakeCache) GetBook(_ context.Context, _ string) (*models.Book, error) {
	return f.getBook, f.getErr
}

func TestHandleTask_OK(t *testing.T) {
	s := New(&fakeStorage{}, &fakeCache{})
	require.NoError(t, s.HandleTask(context.Background(), "t1", "http://x"))
}

func TestHandleTask_CreateErr(t *testing.T) {
	s := New(&fakeStorage{createErr: errors.New("db")}, &fakeCache{})
	require.Error(t, s.HandleTask(context.Background(), "t1", "http://x"))
}

func TestHandleTask_UpdateErr(t *testing.T) {
	s := New(&fakeStorage{updateErr: errors.New("db")}, &fakeCache{})
	require.Error(t, s.HandleTask(context.Background(), "t1", "http://x"))
}

func TestHandleTask_CacheErrIgnored(t *testing.T) {
	s := New(&fakeStorage{}, &fakeCache{setErr: errors.New("redis")})
	require.NoError(t, s.HandleTask(context.Background(), "t1", "http://x"))
}

func TestGetBook_CacheHit(t *testing.T) {
	s := New(
		&fakeStorage{getErr: errors.New("не должен вызываться")},
		&fakeCache{getBook: &models.Book{BookID: "b1"}},
	)
	b, err := s.GetBook(context.Background(), "b1")
	require.NoError(t, err)
	require.Equal(t, "b1", b.BookID)
}

func TestGetBook_CacheMiss(t *testing.T) {
	s := New(
		&fakeStorage{getBook: &models.Book{BookID: "b2"}},
		&fakeCache{getErr: errors.New("miss")},
	)
	b, err := s.GetBook(context.Background(), "b2")
	require.NoError(t, err)
	require.Equal(t, "b2", b.BookID)
}

func TestGetBook_BothErr(t *testing.T) {
	s := New(
		&fakeStorage{getErr: errors.New("db")},
		&fakeCache{getErr: errors.New("miss")},
	)
	_, err := s.GetBook(context.Background(), "b3")
	require.Error(t, err)
}
