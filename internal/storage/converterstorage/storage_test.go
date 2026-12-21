package converterstorage

import (
	"context"
	"errors"
	"testing"

	"github.com/TheSiberianPunk/goparse/internal/models"
	"github.com/pashagolub/pgxmock/v6"
	"github.com/stretchr/testify/require"
)

func TestCreateBook(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	mock.ExpectExec("INSERT INTO books").
		WithArgs("b1", "t1", "http://x", "Title", "/p").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	s := New(mock)
	require.NoError(t, s.CreateBook(context.Background(), &models.Book{
		BookID: "b1", TaskID: "t1", URL: "http://x", Title: "Title", EPUBPath: "/p",
	}))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetBook_OK(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	rows := pgxmock.NewRows([]string{"book_id", "task_id", "url", "title", "epub_path"}).
		AddRow("b1", "t1", "http://x", "Title", "/p")
	mock.ExpectQuery("SELECT book_id").
		WithArgs("b1").
		WillReturnRows(rows)

	s := New(mock)
	got, err := s.GetBook(context.Background(), "b1")
	require.NoError(t, err)
	require.Equal(t, "b1", got.BookID)
}

func TestGetBook_Err(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	mock.ExpectQuery("SELECT book_id").
		WithArgs("x").
		WillReturnError(errors.New("not found"))

	s := New(mock)
	_, err := s.GetBook(context.Background(), "x")
	require.Error(t, err)
}

func TestUpdateTaskStatus(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	mock.ExpectExec("UPDATE tasks").
		WithArgs("done", "b1", "t1").
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	s := New(mock)
	require.NoError(t, s.UpdateTaskStatus(context.Background(), "t1", "done", "b1"))
	require.NoError(t, mock.ExpectationsWereMet())
}
