package producer

import (
	"context"
	"encoding/json"

	"github.com/TheSiberianPunk/goparse/internal/models"
	"github.com/segmentio/kafka-go"
)

// публикации кафки
type Producer struct {
	writer *kafka.Writer
}

func New(w *kafka.Writer) *Producer {
	return &Producer{writer: w}
}

func (p *Producer) PublishTask(ctx context.Context, taskID, url string) error {
	event := models.TaskEvent{TaskID: taskID, URL: url}
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return p.writer.WriteMessages(ctx, kafka.Message{Value: data})
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
