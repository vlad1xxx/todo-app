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
	Delete(userId int, listId int) error
	Update(userId int, listId int, input domain.UpdateListInput) error
}

type TodoItem interface {
	Create(userId int, listId int, item domain.TodoItem) (int, error)
	GetAll(userId int, listId int) ([]domain.TodoItem, error)
	GetById(userId, itemId int) (domain.TodoItem, error)
	Update(userId, itemId int, input domain.UpdateItemInput) error
	Delete(userId, itemId int) error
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
		TodoItem:      postgres.NewTodoItemPostgres(db),
	}
}
