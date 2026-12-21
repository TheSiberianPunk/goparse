package parserstorage

import (
	"context"
	"errors"
	"testing"

	"github.com/TheSiberianPunk/goparse/internal/models"
	"github.com/pashagolub/pgxmock/v6"
	"github.com/stretchr/testify/require"
)

func TestCreateTask(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	mock.ExpectExec("INSERT INTO tasks").
		WithArgs("t1", "http://x", "pending", "").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	s := New(mock)
	require.NoError(t, s.CreateTask(context.Background(), &models.Task{
		TaskID: "t1",
		URL:    "http://x",
		Status: "pending",
	}))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetTask_OK(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	rows := pgxmock.NewRows([]string{"task_id", "url", "status", "book_id"}).
		AddRow("t1", "http://x", "pending", "")
	mock.ExpectQuery("SELECT task_id").
		WithArgs("t1").
		WillReturnRows(rows)

	s := New(mock)
	got, err := s.GetTask(context.Background(), "t1")
	require.NoError(t, err)
	require.Equal(t, "t1", got.TaskID)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetTask_Err(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	mock.ExpectQuery("SELECT task_id").
		WithArgs("x").
		WillReturnError(errors.New("not found"))

	s := New(mock)
	_, err = s.GetTask(context.Background(), "x")
	require.Error(t, err)
}
