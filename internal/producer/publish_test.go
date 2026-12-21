package producer

import (
	"context"
	"testing"

	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"
)

func TestPublishTask_CancelledContext(t *testing.T) {
	w := &kafka.Writer{Addr: kafka.TCP("localhost:1"), Topic: "test"}
	p := New(w)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.Error(t, p.PublishTask(ctx, "t1", "http://x"))
}

func TestClose(t *testing.T) {
	w := &kafka.Writer{Addr: kafka.TCP("localhost:1"), Topic: "test"}
	p := New(w)
	require.NoError(t, p.Close())
}
