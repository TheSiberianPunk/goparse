package redisstorage

import (
	"context"
	"testing"

	"github.com/TheSiberianPunk/goparse/internal/models"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func newTestCache(t *testing.T) *Cache {
	t.Helper()
	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return New(client)
}

func TestSetBook(t *testing.T) {
	c := newTestCache(t)
	require.NoError(t, c.SetBook(context.Background(), &models.Book{
		BookID: "b1", Title: "T",
	}))
}

func TestGetBook_OK(t *testing.T) {
	c := newTestCache(t)
	require.NoError(t, c.SetBook(context.Background(), &models.Book{
		BookID:   "b1",
		TaskID:   "t1",
		URL:      "u",
		Title:    "T",
		EPUBPath: "/p",
	}))

	got, err := c.GetBook(context.Background(), "b1")
	require.NoError(t, err)
	require.Equal(t, "b1", got.BookID)
	require.Equal(t, "T", got.Title)
}

func TestGetBook_Miss(t *testing.T) {
	c := newTestCache(t)
	_, err := c.GetBook(context.Background(), "nope")
	require.Error(t, err)
}
