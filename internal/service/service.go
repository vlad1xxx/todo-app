package service

import (
	"github.com/vlad1xxx/todo-app/internal/domain"
	repo "github.com/vlad1xxx/todo-app/internal/repository"
)

type Authorization interface {
	CreateUser(user domain.User) (int, error)
}

type TodoList interface {
}

type TodoItem interface {
}

type Service struct {
	Authorization
	TodoList
	TodoItem
}

func NewService(repos *repo.Repo) *Service {
	return &Service{
		Authorization: NewAuthService(repos.Authorization),
	}
}
