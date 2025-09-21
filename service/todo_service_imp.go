package service

import (
	"context"
	"database/sql"
	"project_todo/exception"
	"project_todo/helper"
	"project_todo/model/domain"
	"project_todo/model/web"
	"project_todo/repository"

	"github.com/go-playground/validator/v10"
)

type TodoServiceImpl struct {
	TodoRepository repository.TodoRepository // Endpoin
	DB             *sql.DB
	Validate       *validator.Validate
}

func NewTodoService(todoRepository repository.TodoRepository, DB *sql.DB, validate *validator.Validate) TodoService {
	return &TodoServiceImpl{
		TodoRepository: todoRepository,
		DB:             DB,
		Validate:       validate,
	}
}

func (service *TodoServiceImpl) Create(ctx context.Context, request web.TodoCreateRequest) web.TodoResponse {
	// validasi data, apakah sesuai aturan (pada todo create req)
	err := service.Validate.Struct(request)
	helper.PanicIfError(err)

	// memulai transaksi, DB begin supaya operasi di kelompokkan dan cisa di rollback
	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx) // eksekusi jika akan rollback

	// membuat objek dari strutch
	todo := domain.Todo{
		Title:       request.Title,
		IsCompleted: false, // Default value, todo baru
	}

	// menympan value objek ke DB, lalu me return id
	todo = service.TodoRepository.Save(ctx, tx, todo)

	return helper.ToTodoResponse(todo)
}

func (service *TodoServiceImpl) Update(ctx context.Context, request web.TodoUpdateRequest) web.TodoResponse {
	err := service.Validate.Struct(request)
	helper.PanicIfError(err)

	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	todo, err := service.TodoRepository.FindById(ctx, tx, request.Id)
	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
	}

	todo.Title = request.Title
	todo.IsCompleted = request.IsCompleted

	todo = service.TodoRepository.Update(ctx, tx, todo)

	return helper.ToTodoResponse(todo)
}

func (service *TodoServiceImpl) Delete(ctx context.Context, todoId int) {
	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	todo, err := service.TodoRepository.FindById(ctx, tx, todoId)
	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
	}

	service.TodoRepository.Delete(ctx, tx, todo)
}

func (service *TodoServiceImpl) FindById(ctx context.Context, todoId int) web.TodoResponse {
	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	todo, err := service.TodoRepository.FindById(ctx, tx, todoId)
	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
	}

	return helper.ToTodoResponse(todo)
}

func (service *TodoServiceImpl) FindAll(ctx context.Context) []web.TodoResponse {
	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	todos := service.TodoRepository.FindAll(ctx, tx)

	return helper.ToTodoResponses(todos)
}
