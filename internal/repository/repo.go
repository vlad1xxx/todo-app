package repo

import (
	"github.com/vlad1xxx/todo-app/internal/domain"
	"github.com/vlad1xxx/todo-app/internal/repository/postgres"
)

type Authorization interface {
	CreateUser(user domain.User) (int, error)
	GetUser(username, password string) (domain.User, error)
}

type TodoList interface {
	Create(userId int, list domain.TodoList) (int, error)
	GetAll(userId int) ([]domain.TodoList, error)
	GetById(userId int, listId int) (domain.TodoList, error)
	Delete(userId int,	listId int) error
	Update(userId int, listId int, input domain.UpdateListInput) error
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
		TodoList:      postgres.NewTodoListPostgres(db),
	}
}
