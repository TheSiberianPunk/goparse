package parser

import (
	"context"
	"errors"
	"testing"

	parser_api "github.com/TheSiberianPunk/goparse/api/parser_api"
	"github.com/TheSiberianPunk/goparse/internal/models"
	"github.com/stretchr/testify/require"
)

func TestHandler_ParseBook_OK(t *testing.T) {
	h := NewHandler(New(&fakeStorage{}, &fakeProducer{}))
	resp, err := h.ParseBook(context.Background(),
		&parser_api.ParseBookRequest{Url: "http://x"})

	require.NoError(t, err)
	require.NotEmpty(t, resp.TaskId)
	require.Equal(t, "pending", resp.Status)
}

func TestHandler_ParseBook_Err(t *testing.T) {
	h := NewHandler(New(&fakeStorage{createErr: errors.New("db")},
		&fakeProducer{}))

	_, err := h.ParseBook(context.Background(),
		&parser_api.ParseBookRequest{Url: "http://x"})

	require.Error(t, err)
}

func TestHandler_GetTask_OK(t *testing.T) {
	h := NewHandler(New(
		&fakeStorage{getTask: &models.Task{TaskID: "1",
			URL:    "u",
			Status: "pending",
			BookID: "b"}},
		&fakeProducer{},
	))

	got, err := h.GetTask(context.Background(),
		&parser_api.GetTaskRequest{TaskId: "1"})

	require.NoError(t, err)
	require.Equal(t, "1", got.TaskId)
	require.Equal(t, "b", got.BookId)
}

func TestHandler_GetTask_Err(t *testing.T) {
	h := NewHandler(New(&fakeStorage{getErr: errors.New("nf")}, &fakeProducer{}))
	_, err := h.GetTask(context.Background(),
		&parser_api.GetTaskRequest{
			TaskId: "x"})
	require.Error(t, err)
}
