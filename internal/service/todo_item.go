package service

import (
	"github.com/vlad1xxx/todo-app/internal/domain"
	repo "github.com/vlad1xxx/todo-app/internal/repository"
)

type TodoItemService struct {
	repo     repo.TodoItem
	listRepo repo.TodoList
}

func NewTodoItemService(repo repo.TodoItem, listRepo repo.TodoList) *TodoItemService {
	return &TodoItemService{
		repo:     repo,
		listRepo: listRepo,
	}
}

func (s *TodoItemService) Create(userId, listId int, item domain.TodoItem) (int, error) {
	_, err := s.listRepo.GetById(userId, listId)
	if err != nil {
		// fix
		return 0, err
	}

	return s.repo.Create(userId, listId, item)
}

func (s *TodoItemService) GetAll(userId, listId int) ([]domain.TodoItem, error) {
	return s.repo.GetAll(userId, listId)
}

func (s *TodoItemService) GetById(userId, itemId int) (domain.TodoItem, error) {
	return s.repo.GetById(userId, itemId)
}

func (s *TodoItemService) Update(userId, itemId int, input domain.UpdateItemInput) error {
	return s.repo.Update(userId, itemId, input)
}

func (s *TodoItemService) Delete(userId, itemId int) error {
	return s.repo.Delete(userId, itemId)
}
