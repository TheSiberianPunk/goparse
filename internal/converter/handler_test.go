package converter

import (
	"context"
	"errors"
	"testing"

	converter_api "github.com/TheSiberianPunk/goparse/api/converter_api"
	"github.com/TheSiberianPunk/goparse/internal/models"
	"github.com/stretchr/testify/require"
)

func TestHandler_GetBook_OK(t *testing.T) {
	h := NewHandler(New(
		&fakeStorage{},
		&fakeCache{getBook: &models.Book{BookID: "b1", TaskID: "t1", URL: "u", Title: "T", EPUBPath: "/p"}},
	))
	got, err := h.GetBook(context.Background(), &converter_api.GetBookRequest{BookId: "b1"})
	require.NoError(t, err)
	require.Equal(t, "b1", got.BookId)
	require.Equal(t, "T", got.Title)
}

func TestHandler_GetBook_Err(t *testing.T) {
	h := NewHandler(New(
		&fakeStorage{getErr: errors.New("db")},
		&fakeCache{getErr: errors.New("miss")},
	))
	_, err := h.GetBook(context.Background(), &converter_api.GetBookRequest{BookId: "x"})
	require.Error(t, err)
}
