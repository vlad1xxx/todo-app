package repo

import (
	"github.com/vlad1xxx/todo-app/internal/domain"
	"github.com/vlad1xxx/todo-app/internal/repository/postgres"
)

type Authorization interface {
	CreateUser(user domain.User) (int, error)
}

type TodoList interface {
}

type TodoItem interface {
}

type Repo struct {
	Authorization
	TodoList
	TodoItem
}

func NewRepo(db *postgres.PostgresDB) *Repo {
	return &Repo{
		Authorization: postgres.NewAuthPostgres(db),
	}
}
