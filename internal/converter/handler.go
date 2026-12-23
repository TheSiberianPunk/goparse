package converter

import (
	"context"

	converter_api "github.com/TheSiberianPunk/goparse/api/converter_api"
)

// обработка grpc
type Handler struct {
	// нет смысла все методы интерфейса делать
	converter_api.UnimplementedConverterServiceServer
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// из converter proto
func (h *Handler) GetBook(ctx context.Context, req *converter_api.GetBookRequest) (*converter_api.Book, error) {
	book, err := h.service.GetBook(ctx, req.BookId)
	if err != nil {
		return nil, err
	}
	return &converter_api.Book{
		BookId:   book.BookID,
		TaskId:   book.TaskID,
		Url:      book.URL,
		Title:    book.Title,
		EpubPath: book.EPUBPath,
	}, nil
}
