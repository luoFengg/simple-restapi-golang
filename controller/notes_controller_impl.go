package controller

import (
	"belajar-restapi-golang/helper"
	"belajar-restapi-golang/model/web"
	"belajar-restapi-golang/service"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

type NotesControllerImpl struct {
	NotesService service.NotesService
}

func NewNotesController(notesService service.NotesService) NotesController {
	return &NotesControllerImpl{
		NotesService: notesService,
	}
}

func (controller *NotesControllerImpl) Create(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	// TODO: Implement create logic
	// panic("implement me")

	notesCreateRequest := web.NotesCreateRequest{}
	helper.ReadFromRequestBody(request, &notesCreateRequest)

	notesResponse := controller.NotesService.Create(request.Context(), notesCreateRequest)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   notesResponse,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *NotesControllerImpl) Update(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	// TODO: Implement update logic
	// panic("implement me")

	notesUpdateRequest := web.NotesUpdateRequest{}

	helper.ReadFromRequestBody(request, &notesUpdateRequest)

	noteId := params.ByName("noteId")
	notesUpdateRequest.Id = noteId

	notesResponse := controller.NotesService.Update(request.Context(), notesUpdateRequest)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   notesResponse,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *NotesControllerImpl) Delete(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	// TODO: Implement delete logic
	// panic("implement me")

	
	noteId := params.ByName("noteId")
	controller.NotesService.Delete(request.Context(), noteId)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *NotesControllerImpl) FindById(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	// TODO: Implement find by id logic
	// panic("implement me")

	noteId := params.ByName("noteId")
	notesResponse := controller.NotesService.FindById(request.Context(), noteId)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   notesResponse,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *NotesControllerImpl) FindAll(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	// TODO: Implement find all logic
	// panic("implement me")

	notesResponses := controller.NotesService.FindAll(request.Context())
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   notesResponses,
	}

	helper.WriteToResponseBody(writer, webResponse)
}