package main

import (
	"net/http"
	"project_todo/app"
	"project_todo/controller"
	"project_todo/helper"
	"project_todo/repository"
	"project_todo/service"

	"github.com/go-playground/validator/v10"
	_ "github.com/go-sql-driver/mysql"
	"github.com/rs/cors"
)

func main() {

	db := app.NewDB()
	validate := validator.New()
	todoRepository := repository.NewTodoRepository()
	todoService := service.NewTodoService(todoRepository, db, validate)
	todoController := controller.NewTodoController(todoService)
	router := app.NewRouter(todoController)

	// Konfigurasi CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://127.0.0.1:5500"}, // Ganti dengan URL asal frontend Anda
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "X-API-Key"},
		AllowCredentials: true,
	})

	// Bungkus router dengan middleware CORS
	handler := c.Handler(router)
	// handler := c.Handler(middleware.NewAuthMiddleware(router))

	server := http.Server{
		Addr:    "localhost:3000",
		Handler: handler, // Menggunakan handler yang sudah dibungkus CORS
	}

	err := server.ListenAndServe()
	helper.PanicIfError(err)
}
