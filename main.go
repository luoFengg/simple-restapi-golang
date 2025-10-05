package main

import (
	"belajar-restapi-golang/helper"
	"belajar-restapi-golang/middleware"
	"net/http"

	"github.com/go-playground/validator/v10"
)


func NewServer(authMiddleware *middleware.AuthMiddleware) *http.Server {
	return &http.Server{
		Addr:    "localhost:3000",
		Handler: authMiddleware,
	}
}

func NewValidator() *validator.Validate {
    return validator.New()
}

func main() {

	// db := app.NewDB()
	// validator := validator.New()
	
	// notesRepository := repository.NewNotesRepository()
	// notesService := service.NewNotesService(notesRepository, db, validator)
	// notesController := controller.NewNotesController(notesService)
	// router := app.NewRouter(notesController)


	// fmt.Println("Starting server on localhost:3000")
	// server := http.Server{
	// 	Addr:    "localhost:3000",
	// 	Handler: middleware.NewAuthMiddleware(router),
	// }

	server := InitializedServer()
	println("Starting server on localhost:3000")

	err := server.ListenAndServe()
	helper.PanicIfError(err)
}