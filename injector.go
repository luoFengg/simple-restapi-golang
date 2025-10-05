//go:build wireinject
// +build wireinject

package main

import (
	"belajar-restapi-golang/app"
	"belajar-restapi-golang/controller"
	"belajar-restapi-golang/middleware"
	"belajar-restapi-golang/repository"
	"belajar-restapi-golang/service"
	"net/http"

	"github.com/google/wire"
	"github.com/julienschmidt/httprouter"
)

func InitializedServer() *http.Server {
	wire.Build(
		app.NewDB,
		NewValidator,
		repository.NewNotesRepository,
		service.NewNotesService,
		controller.NewNotesController,
		app.NewRouter,
		wire.Bind(new(http.Handler), new(*httprouter.Router)), 
		middleware.NewAuthMiddleware,
		NewServer,
	)
	return nil
}