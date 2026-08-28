package service

import (
	"github.com/smartcraze/todo/internal/models"
	"github.com/smartcraze/todo/internal/repository"
)

type TodoService struct {
	repository *repository.TodoRepository
}

func NewTodoService(repository *repository.TodoRepository) *TodoService {
	return &TodoService{
		repository: repository,
	}
}

func (s *TodoService) GetAllTodos() ([]models.Todo, error) {
	return s.repository.GetTodos()
}
