package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	sq "github.com/Masterminds/squirrel"
	"github.com/vlad1xxx/todo-app/internal/domain"
)

type TodoItemPostgres struct {
	db *PostgresDB
}

func NewTodoItemPostgres(db *PostgresDB) *TodoItemPostgres {
	return &TodoItemPostgres{db: db}
}

func (r *TodoItemPostgres) Create(userId, listId int, item domain.TodoItem) (int, error) {
	ctx := context.Background()

	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	query, args, err := r.db.Builder.
		Insert(todoItemsTable).
		Columns("title", "description").
		Values(item.Title, item.Description).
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
		Insert(listsItemsTable).
		Columns("item_id", "list_id").
		Values(id, listId).
		ToSql()

	if err != nil {
		return 0, fmt.Errorf("failed to build query: %w", err)
	}

	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return 0, fmt.Errorf("failed to create list_item relation: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return id, nil
}

func (r *TodoItemPostgres) GetAll(userId, listId int) ([]domain.TodoItem, error) {

	query, args, err := r.db.Builder.
		Select("ti.id", "ti.title", "ti.description", "ti.done").
		From(todoItemsTable + " ti").
		InnerJoin(listsItemsTable + " li ON li.item_id = ti.id").
		InnerJoin(usersListsTable + " ul ON ul.list_id = li.list_id").
		Where(sq.Eq{"li.list_id": listId, "ul.user_id": userId}).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	cur, err := r.db.Pool.Query(context.Background(), query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo items: %w", err)
	}
	defer cur.Close()

	var items []domain.TodoItem
	for cur.Next() {
		var item domain.TodoItem
		if err := cur.Scan(&item.ID, &item.Title, &item.Description, &item.Done); err != nil {
			return nil, fmt.Errorf("failed to scan todo item: %w", err)
		}

		items = append(items, item)
	}

	if err := cur.Err(); err != nil {
		return nil, fmt.Errorf("cur error: %w", err)
	}

	return items, nil
}

func (r *TodoItemPostgres) GetById(userId, itemId int) (domain.TodoItem, error) {
	query, args, err := r.db.Builder.
		Select("ti.id", "ti.title", "ti.description", "ti.done").
		From(todoItemsTable + " ti").
		InnerJoin(listsItemsTable + " li ON li.item_id = ti.id").
		InnerJoin(usersListsTable + " ul ON ul.list_id = li.list_id").
		Where(sq.Eq{"ti.id": itemId, "ul.user_id": userId}).
		ToSql()

	if err != nil {
		return domain.TodoItem{}, fmt.Errorf("failed to build query: %w", err)
	}

	var input domain.TodoItem
	if err := r.db.Pool.QueryRow(context.Background(), query, args...).Scan(&input.ID, &input.Title, &input.Description, &input.Done); err != nil {
		return domain.TodoItem{}, fmt.Errorf("failed to get todo item: %w", err)
	}

	return input, nil
}

func (r *TodoItemPostgres) Delete(userId, itemId int) error {
	ctx := context.Background()

	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := fmt.Sprintf(`
	DELETE FROM %s li
	USING %s ti, %s ul
	WHERE li.item_id = ti.id
	  AND ul.list_id = li.list_id
	  AND ti.id = $1
	  AND ul.user_id = $2
`, listsItemsTable, todoItemsTable, usersListsTable)


	cmd, err := tx.Exec(ctx, query, itemId, userId)
	if err != nil {
		return fmt.Errorf("failed to delete list_item relation: %w", err)
	}

	if cmd.RowsAffected() == 0 {
		return errors.New("todo item not found or access denied")
	}

	query, args, err := r.db.Builder.
		Delete(todoItemsTable).
		Where(sq.Eq{"id": itemId}).
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build delete todo_item query: %w", err)
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to delete todo item: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *TodoItemPostgres) Update(userId, itemId int, input domain.UpdateItemInput) error {
	ctx := context.Background()

	setParts := []string{}
	args := []interface{}{}
	argPos := 1

	setParts = append(setParts, fmt.Sprintf("title = $%d", argPos))
	args = append(args, input.Title)
	argPos++

	setParts = append(setParts, fmt.Sprintf("description = $%d", argPos))
	args = append(args, input.Description)
	argPos++

	setParts = append(setParts, fmt.Sprintf("done = $%d", argPos))
	args = append(args, input.Done)
	argPos++

	args = append(args, userId, itemId)

	query := fmt.Sprintf(`
		UPDATE %s ti
		SET %s
		FROM %s li
		INNER JOIN %s ul ON ul.list_id = li.list_id
		WHERE ti.id = li.item_id
		  AND ul.user_id = $%d
		  AND ti.id = $%d
	`, todoItemsTable, strings.Join(setParts, ", "), listsItemsTable, usersListsTable, argPos, argPos+1)

	cmd, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update todo item: %w", err)
	}

	if cmd.RowsAffected() == 0 {
		return errors.New("todo item not found or access denied")
	}

	return nil
}
