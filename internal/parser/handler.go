package parser

import (
	"context"

	parser_api "github.com/TheSiberianPunk/goparse/api/parser_api"
)

// логика та же что в converter/handler.go
type Handler struct {
	parser_api.UnimplementedParserServiceServer
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ParseBook(ctx context.Context, req *parser_api.ParseBookRequest) (*parser_api.ParseBookResponse, error) {
	task, err := h.service.ParseBook(ctx, req.Url)
	if err != nil {
		return nil, err
	}
	return &parser_api.ParseBookResponse{TaskId: task.TaskID, Status: task.Status}, nil
}

func (h *Handler) GetTask(ctx context.Context, req *parser_api.GetTaskRequest) (*parser_api.Task, error) {
	task, err := h.service.GetTask(ctx, req.TaskId)
	if err != nil {
		return nil, err
	}
	return &parser_api.Task{
		TaskId: task.TaskID,
		Url:    task.URL,
		Status: task.Status,
		BookId: task.BookID,
	}, nil
}
