package postgres

import (
	"context"
	"fmt"
	"errors"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/vlad1xxx/todo-app/internal/domain"
)

type AuthPostgres struct {
	db *PostgresDB
}

func NewAuthPostgres(db *PostgresDB) *AuthPostgres {
	return &AuthPostgres{db: db}
}

func (r *AuthPostgres) CreateUser(user domain.User) (int, error) {
	query, args, err := r.db.Builder.
		Insert(usersTable).
		Columns("name", "username", "password_hash").
		Values(user.Name, user.Username, user.Password).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return -1, fmt.Errorf("failed to build query: %w", err)
	}
	var id int
	err = r.db.Pool.QueryRow(context.Background(), query, args...).Scan(&id)
	if err != nil {
		return -1, fmt.Errorf("failed to create user: %w", err)
	}
	return id, nil

}

func (r *AuthPostgres) GetUser(username, password string) (domain.User, error) {
	var user domain.User

	query, args, err := r.db.Builder.
	Select("id", "name", "username").
	From(usersTable).
	Where(sq.Eq{"username": username, "password_hash": password}).
	ToSql()

	if err != nil {
		return user, fmt.Errorf("failed to build query: %w", err)
	}

	err = r.db.Pool.QueryRow(context.Background(), query, args...).Scan(&user.ID, &user.Name, &user.Username)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user, fmt.Errorf("user not found")
		}
		return user, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}
