package tasks

import (
	"encoding/json"
	"errors"
	"io"
	"os"
)

type JSONTaskRepository struct {
	File string
}

func (r *JSONTaskRepository) Load() ([]Task, error) {
	if _, err := os.Stat(r.File); os.IsNotExist(err) {
		return []Task{}, nil
	}

	file, err := os.Open(r.File)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var tasks []Task
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&tasks); err != nil {
		if errors.Is(err, os.ErrInvalid) || errors.Is(err, io.EOF) {
			return []Task{}, nil
		}

		return nil, err
	}

	return tasks, nil
}

func (r *JSONTaskRepository) Save(tasks []Task) error {
	file, err := os.Create(r.File)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", " ")
	return encoder.Encode(tasks)
}
