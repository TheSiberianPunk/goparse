package converterstorage

import (
	"context"

	"github.com/TheSiberianPunk/goparse/internal/models"
)

func (s *Storage) GetBook(ctx context.Context, id string) (*models.Book, error) {
	var b models.Book
	err := s.pool.QueryRow(ctx,
		`SELECT book_id, task_id, url, title, epub_path FROM books WHERE book_id=$1`, id).
		Scan(&b.BookID, &b.TaskID, &b.URL, &b.Title, &b.EPUBPath)
	if err != nil {
		return nil, err
	}
	return &b, nil
}
