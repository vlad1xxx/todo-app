package postgres

import "github.com/vlad1xxx/todo-app/internal/domain"

type AuthPostgres struct {
	db *PostgresDB
}

func NewAuthPostgres(db *PostgresDB) *AuthPostgres {
	return &AuthPostgres{db: db}
}

func (a *AuthPostgres) CreateUser(user domain.User) (int, error) {
	
	return 0, nil
}