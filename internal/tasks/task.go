package tasks

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

const taskFile = "task.json"

func LoadTasks() ([]Task, error) {
	if _, err := os.Stat(taskFile); os.IsNotExist(err) {
		return []Task{}, nil
	}

	file, err := os.Open(taskFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var tasks []Task
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&tasks); err != nil {
		if errors.Is(err, os.ErrInvalid) || errors.Is(err, os.EOF) {
			return []Task{}, nil
		}

		return nil, err
	}

	return tasks, nil
}
