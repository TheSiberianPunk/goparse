package redisstorage

import (
	"context"
	"encoding/json"
	"time"

	"github.com/TheSiberianPunk/goparse/internal/models"
	"github.com/redis/go-redis/v9"
)

// логика та же что для постгреса, но разбивать было лень
type Cache struct {
	client *redis.Client
}

func New(client *redis.Client) *Cache {
	return &Cache{client: client}
}

func (c *Cache) SetBook(ctx context.Context, b *models.Book) error {
	data, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, "book:"+b.BookID, data, 10*time.Minute).Err()
}

func (c *Cache) GetBook(ctx context.Context, id string) (*models.Book, error) {
	data, err := c.client.Get(ctx, "book:"+id).Bytes()
	if err != nil {
		return nil, err
	}
	var b models.Book
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

func (c *Cache) Close() error {
	return c.client.Close()
}
