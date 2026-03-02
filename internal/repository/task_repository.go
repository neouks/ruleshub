package repository

import (
	"ruleshub/internal/model"
)

type TaskRepository struct {
	*BaseRepository[*model.Task]
}

func NewTaskRepository(db *MongoDB) *TaskRepository {
	return &TaskRepository{
		BaseRepository: NewBaseRepository[*model.Task](db.DB, "tasks"),
	}
}
