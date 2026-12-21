package consumer

import (
	"context"
	"encoding/json"
	"log"

	"github.com/TheSiberianPunk/goparse/internal/converter"
	"github.com/TheSiberianPunk/goparse/internal/models"
	"github.com/segmentio/kafka-go"
)

func Consume(ctx context.Context, reader *kafka.Reader, service *converter.Service) {
	for {
		message, err := reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("err: %v", err)
			continue
		}
		handleMessage(ctx, message.Value, service)
	}
}

func handleMessage(ctx context.Context, data []byte, service *converter.Service) {
	var event models.TaskEvent
	if err := json.Unmarshal(data, &event); err != nil {
		log.Printf("err: %v", err)
		return
	}
	if err := service.HandleTask(ctx, event.TaskID, event.URL); err != nil {
		log.Printf("err: %v", err)
	}
}
