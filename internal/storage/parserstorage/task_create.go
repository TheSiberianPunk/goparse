package parserstorage

import (
	"context"

	"github.com/TheSiberianPunk/goparse/internal/models"
)

func (s *Storage) CreateTask(ctx context.Context, task *models.Task) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO tasks (task_id, url, status, book_id)
		VALUES ($1,$2,$3,$4)`,
		task.TaskID, task.URL, task.Status, task.BookID)
	return err
}
