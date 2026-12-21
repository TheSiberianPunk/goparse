package converterstorage

import "context"

func (s *Storage) UpdateTaskStatus(ctx context.Context, taskID, status, bookID string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE tasks SET status=$1, book_id=$2 WHERE task_id=$3`,
		status, bookID, taskID)
	return err
}
