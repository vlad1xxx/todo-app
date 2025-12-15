package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	sq "github.com/Masterminds/squirrel"
	"github.com/vlad1xxx/todo-app/internal/domain"
)

type TodoListPostgres struct {
	db *PostgresDB
}

func NewTodoListPostgres(db *PostgresDB) *TodoListPostgres {
	return &TodoListPostgres{db: db}
}

func (r *TodoListPostgres) Create(userId int, list domain.TodoList) (int, error) {
	ctx := context.Background()

	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	query, args, err := r.db.Builder.
		Insert(todoListsTable).
		Columns("title", "description").
		Values(list.Title, list.Description).
		Suffix("RETURNING id").
		ToSql()

	if err != nil {
		return 0, fmt.Errorf("failed to build query: %w", err)
	}

	var id int
	if err := tx.QueryRow(ctx, query, args...).Scan(&id); err != nil {
		return 0, fmt.Errorf("failed to create todo list: %w", err)
	}

	query, args, err = r.db.Builder.
		Insert(usersListsTable).
		Columns("user_id", "list_id").
		Values(userId, id).
		ToSql()

	if err != nil {
		return 0, fmt.Errorf("failed to build query: %w", err)
	}

	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return 0, fmt.Errorf("failed to create user_list relation: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return id, nil
}

func (r *TodoListPostgres) GetAll(userId int) ([]domain.TodoList, error) {
	query, args, err := r.db.Builder.
		Select("tl.id", "tl.title", "tl.description").
		From(todoListsTable + " tl").
		InnerJoin(usersListsTable + " ul ON ul.list_id = tl.id").
		Where(sq.Eq{"ul.user_id": userId}).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	cur, err := r.db.Pool.Query(context.Background(), query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo lists: %w", err)
	}
	defer cur.Close()

	var lists []domain.TodoList
	for cur.Next() {
		var list domain.TodoList
		if err := cur.Scan(&list.ID, &list.Title, &list.Description); err != nil {
			return nil, fmt.Errorf("failed to scan todo list: %w", err)
		}
		lists = append(lists, list)
	}

	if err := cur.Err(); err != nil {
		return nil, fmt.Errorf("cur error: %w", err)
	}

	return lists, nil
}

func (r *TodoListPostgres) GetById(userId int, listId int) (domain.TodoList, error) {
	query, args, err := r.db.Builder.
		Select("tl.id", "tl.title", "tl.description").
		From(todoListsTable + " tl").
		InnerJoin(usersListsTable + " ul ON ul.list_id = tl.id").
		Where(sq.Eq{"ul.user_id": userId, "ul.list_id": listId}).
		ToSql()

	if err != nil {
		return domain.TodoList{}, fmt.Errorf("failed to build query: %w", err)
	}

	var list domain.TodoList
	err = r.db.Pool.QueryRow(context.Background(), query, args...).
		Scan(&list.ID, &list.Title, &list.Description)
	if err != nil {
		return domain.TodoList{}, fmt.Errorf("failed to get todo list: %w", err)
	}

	return list, nil
}

func (r *TodoListPostgres) Delete(userId int, listId int) error {
	ctx := context.Background()

	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query, args, err := r.db.Builder.
	Delete(usersListsTable).
	Where(sq.Eq{
		"user_id": userId,
		"list_id": listId,
	}).
	ToSql()

	if err != nil {
		return err
	}
	
	cmd, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to delete user_list relation: %w", err)
	}

	if cmd.RowsAffected() == 0 {
		return errors.New("todo list not found or access denied")
	}

	query, args, err = r.db.Builder.
		Delete(todoListsTable).
		Where(sq.Eq{"id": listId}).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build delete todo_list query: %w", err)
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to delete todo list: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil

}

func (r *TodoListPostgres) Update(userId int, listId int, input domain.UpdateListInput) error {
	ctx := context.Background()

	setParts := []string{}
	args := []interface{}{}
	argPos := 1

	if input.Title != nil {
		setParts = append(setParts, fmt.Sprintf("title = $%d", argPos))
		args = append(args, *input.Title)
		argPos++
	}
	if input.Description != nil {
		setParts = append(setParts, fmt.Sprintf("description = $%d", argPos))
		args = append(args, *input.Description)
		argPos++
	}

	if len(setParts) == 0 {
		return errors.New("no fields to update")
	}

	args = append(args, userId, listId)

	query := fmt.Sprintf(`
		UPDATE %s tl
		SET %s
		FROM %s ul
		WHERE tl.id = ul.list_id
		  AND ul.user_id = $%d
		  AND ul.list_id = $%d
	`, todoListsTable, strings.Join(setParts, ", "), usersListsTable, argPos, argPos+1)

	cmd, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update todo list: %w", err)
	}

	if cmd.RowsAffected() == 0 {
		return errors.New("todo list not found or access denied")
	}

	return nil
}

