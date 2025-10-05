package service

import (
	"belajar-restapi-golang/exception"
	"belajar-restapi-golang/helper"
	"belajar-restapi-golang/model/domain"
	"belajar-restapi-golang/model/web"
	"belajar-restapi-golang/repository"
	"context"
	"database/sql"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type NotesServiceImpl struct {
	NotesRepository repository.NotesRepository
	DB              *sql.DB
	Validator       *validator.Validate
}

func NewNotesService(notesRepository repository.NotesRepository, DB *sql.DB, validate *validator.Validate) NotesService {
	return &NotesServiceImpl{
		NotesRepository: notesRepository,
		DB:              DB,
		Validator:       validate,
	}
}

// Create implements NotesService interface
func (service *NotesServiceImpl) Create(ctx context.Context, request web.NotesCreateRequest) web.NotesResponse {
	// TODO: Implement create logic
	// panic("implement me")


	err := service.Validator.Struct(request)
	helper.PanicIfError(err)

	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	id := uuid.New().String()
	customId := "notes-" + id

	notes := domain.Notes{
		Id:        customId,
		Title:     request.Title,
		Body:      request.Body,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}


	notes = service.NotesRepository.Save(ctx, tx, &notes)

	return helper.ToNotesResponse(notes)
}

// Update implements NotesService interface
func (service *NotesServiceImpl) Update(ctx context.Context, request web.NotesUpdateRequest) web.NotesResponse {
	// TODO: Implement update logic
	// panic("implement me")

	err := service.Validator.Struct(request)
	helper.PanicIfError(err)
	

	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	note, err := service.NotesRepository.FindById(ctx, tx, request.Id)
	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
	}

	note.Title = request.Title
	note.Body = request.Body
	note.UpdatedAt = time.Now()

	note = service.NotesRepository.Update(ctx, tx, &note)

	return helper.ToNotesResponse(note)
}

// Delete implements NotesService interface
func (service *NotesServiceImpl) Delete(ctx context.Context, noteId string) {
	// TODO: Implement delete logic
	// panic("implement me")

	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	note, err := service.NotesRepository.FindById(ctx, tx, noteId)
	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
	}

	service.NotesRepository.Delete(ctx, tx, note.Id)
}

// FindById implements NotesService interface
func (service *NotesServiceImpl) FindById(ctx context.Context, noteId string) web.NotesResponse {
	// TODO: Implement find by id logic
	// panic("implement me")

	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	note, err := service.NotesRepository.FindById(ctx, tx, noteId)
	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
	}

	return helper.ToNotesResponse(note)
}



// FindAll implements NotesService interface
func (service *NotesServiceImpl) FindAll(ctx context.Context) []web.NotesResponse {
	// TODO: Implement find all logic
	// panic("implement me")

	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	notes := service.NotesRepository.FindAll(ctx, tx)

	var notesResponse []web.NotesResponse
	for _, note := range notes {
		notesResponse = append(notesResponse, helper.ToNotesResponse(note))
	}

	return notesResponse
}