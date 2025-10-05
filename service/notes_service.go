package service

import (
	"belajar-restapi-golang/model/web"
	"context"
)

type NotesService interface {
	Create(ctx context.Context, request web.NotesCreateRequest) web.NotesResponse
	Update(ctx context.Context, request web.NotesUpdateRequest) web.NotesResponse
	Delete(ctx context.Context, noteId string) 
	FindById(ctx context.Context, noteId string) web.NotesResponse
	FindAll(ctx context.Context) []web.NotesResponse
}