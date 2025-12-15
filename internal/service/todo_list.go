package service

import (
	"github.com/vlad1xxx/todo-app/internal/domain"
	repo "github.com/vlad1xxx/todo-app/internal/repository"
)

type TodoListService struct {
	repo repo.TodoList
}

func NewTodoListService(repo repo.TodoList) *TodoListService {
	return &TodoListService{repo: repo}
}

func (s *TodoListService) Create(userId int, list domain.TodoList) (int, error) {
	return s.repo.Create(userId, list)
}

func (s *TodoListService) GetAll(userId int) ([]domain.TodoList, error) {
	return s.repo.GetAll(userId)
}

func (s *TodoListService) GetById(userId int, listId int) (domain.TodoList, error) {
	return s.repo.GetById(userId, listId)
}

func (s *TodoListService) Delete(userId int, listId int) error {
	return s.repo.Delete(userId, listId)
}

func (s *TodoListService) Update(userId int, listId int, input domain.UpdateListInput) error {
	return s.repo.Update(userId, listId, input)
}
