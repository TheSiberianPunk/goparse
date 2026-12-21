package parserstorage

import (
	"context"

	"github.com/TheSiberianPunk/goparse/internal/models"
)

func (s *Storage) GetTask(ctx context.Context, id string) (*models.Task, error) {
	var t models.Task
	err := s.pool.QueryRow(ctx,
		`SELECT task_id, url, status, book_id FROM tasks WHERE task_id=$1`, id).
		Scan(&t.TaskID, &t.URL, &t.Status, &t.BookID)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
