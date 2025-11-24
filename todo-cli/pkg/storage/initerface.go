package storage

import "todo-cli/pkg/models"

type Storage interface {
	Save(tasks []models.Task) error
	Load() ([]models.Task, error)
}