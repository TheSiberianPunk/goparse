package parser

import (
	"context"
	"errors"
	"testing"

	"github.com/TheSiberianPunk/goparse/internal/models"
	"github.com/stretchr/testify/require"
)

type fakeStorage struct {
	createErr error
	getTask   *models.Task
	getErr    error
}

func (f *fakeStorage) CreateTask(_ context.Context, _ *models.Task) error {
	return f.createErr
}
func (f *fakeStorage) GetTask(_ context.Context, _ string) (*models.Task, error) {
	return f.getTask, f.getErr
}

type fakeProducer struct{ err error }

func (f *fakeProducer) PublishTask(_ context.Context, _, _ string) error {
	return f.err
}

func TestParseBook_OK(t *testing.T) {
	s := New(&fakeStorage{}, &fakeProducer{})
	task, err := s.ParseBook(context.Background(), "http://x")
	require.NoError(t, err)
	require.Equal(t, "pending", task.Status)
	require.NotEmpty(t, task.TaskID)
}

func TestParseBook_CreateTaskErr(t *testing.T) {
	s := New(&fakeStorage{createErr: errors.New("db")}, &fakeProducer{})
	_, err := s.ParseBook(context.Background(), "http://x")
	require.Error(t, err)
}

func TestParseBook_PublishErr(t *testing.T) {
	s := New(&fakeStorage{}, &fakeProducer{err: errors.New("kafka")})
	_, err := s.ParseBook(context.Background(), "http://x")
	require.Error(t, err)
}

func TestGetTask_OK(t *testing.T) {
	s := New(&fakeStorage{getTask: &models.Task{TaskID: "1", Status: "pending"}},
		&fakeProducer{})
	got, err := s.GetTask(context.Background(), "1")
	require.NoError(t, err)
	require.Equal(t, "1", got.TaskID)
}

func TestGetTask_Err(t *testing.T) {
	s := New(&fakeStorage{getErr: errors.New("not found")},
		&fakeProducer{})
	_, err := s.GetTask(context.Background(), "x")
	require.Error(t, err)
}
