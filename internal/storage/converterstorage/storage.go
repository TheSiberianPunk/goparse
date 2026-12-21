package converterstorage

import "github.com/TheSiberianPunk/goparse/internal/storage"

type Storage struct {
	pool storage.DB
}

func New(pool storage.DB) *Storage {
	return &Storage{pool: pool}
}

func (s *Storage) Close() {
	s.pool.Close()
}
