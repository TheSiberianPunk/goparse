package models

type Task struct {
	TaskID string
	URL    string
	Status string
	BookID string
}

type Book struct {
	BookID   string
	TaskID   string
	URL      string
	Title    string
	EPUBPath string
}

type TaskEvent struct {
	TaskID string `json:"task_id"`
	URL    string `json:"url"`
}
