package repository

import (
	"context"
	"database/sql"
	"errors"
	"project_todo/helper"
	"project_todo/model/domain"
)

type TodoRepositoryImpl struct {
}

func NewTodoRepository() TodoRepository {
	return &TodoRepositoryImpl{}
}

func (repository *TodoRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, todo domain.Todo) domain.Todo {
	SQL := "insert into todo(title, is_completed) values (?, ?)"
	result, err := tx.ExecContext(ctx, SQL, todo.Title, todo.IsCompleted)
	helper.PanicIfError(err)

	id, err := result.LastInsertId() // mengambil id
	helper.PanicIfError(err)

	todo.Id = int(id)
	return todo
}

func (repository *TodoRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, todo domain.Todo) domain.Todo {
	SQL := "update todo set title = ?, is_completed = ? where id = ?"
	_, err := tx.ExecContext(ctx, SQL, todo.Title, todo.IsCompleted, todo.Id)
	helper.PanicIfError(err)

	return todo
}

func (repository *TodoRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, todo domain.Todo) {
	SQL := "delete from todo where id = ?"
	_, err := tx.ExecContext(ctx, SQL, todo.Id)
	helper.PanicIfError(err)
}

func (repository *TodoRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, todoId int) (domain.Todo, error) {
	SQL := "select id, title, is_completed from todo where id = ?"
	rows, err := tx.QueryContext(ctx, SQL, todoId)
	helper.PanicIfError(err)
	defer rows.Close()

	todo := domain.Todo{}
	if rows.Next() {
		err := rows.Scan(&todo.Id, &todo.Title, &todo.IsCompleted)
		helper.PanicIfError(err)
		return todo, nil
	} else {
		return todo, errors.New("todo is not found")
	}
}

func (repository *TodoRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx) []domain.Todo {
	SQL := "select id, title, is_completed from todo"
	rows, err := tx.QueryContext(ctx, SQL)
	helper.PanicIfError(err)
	defer rows.Close()

	var todos []domain.Todo
	for rows.Next() {
		todo := domain.Todo{}
		err := rows.Scan(&todo.Id, &todo.Title, &todo.IsCompleted)
		helper.PanicIfError(err)
		todos = append(todos, todo)
	}
	return todos
}
