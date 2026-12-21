package converterstorage

import (
	"context"

	"github.com/TheSiberianPunk/goparse/internal/models"
)

func (s *Storage) CreateBook(ctx context.Context, b *models.Book) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO books (book_id, task_id, url, title, epub_path)
		VALUES ($1,$2,$3,$4,$5)`,
		b.BookID, b.TaskID, b.URL, b.Title, b.EPUBPath)
	return err
}
