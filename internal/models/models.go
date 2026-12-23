package models

// tasks в постгре и parser_api.Task в грпс
type Task struct {
	TaskID string
	URL    string
	Status string
	BookID string
}

// books, converter_api.Book
type Book struct {
	BookID   string
	TaskID   string
	URL      string
	Title    string
	EPUBPath string
}

// для кафки parse.tasks
type TaskEvent struct {
	TaskID string `json:"task_id"`
	URL    string `json:"url"`
}
