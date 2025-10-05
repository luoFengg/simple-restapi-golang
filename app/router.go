package app

import (
	"belajar-restapi-golang/controller"
	"belajar-restapi-golang/exception"

	"github.com/julienschmidt/httprouter"
)

func NewRouter(notesController controller.NotesController) *httprouter.Router {
router := httprouter.New()

router.GET("/api/notes", notesController.FindAll)
	router.GET("/api/notes/:noteId", notesController.FindById)
	router.POST("/api/notes", notesController.Create)
	router.PUT("/api/notes/:noteId", notesController.Update)
	router.DELETE("/api/notes/:noteId", notesController.Delete)

	router.PanicHandler = exception.ErrorHandler

	return router
}