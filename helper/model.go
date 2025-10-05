package helper

import (
	"belajar-restapi-golang/model/domain"
	"belajar-restapi-golang/model/web"
)

func ToNotesResponse(notes domain.Notes) web.NotesResponse {
	return web.NotesResponse{
		Id:        notes.Id,
		Title:     notes.Title,
		Body:      notes.Body,
		CreatedAt: notes.CreatedAt,
		UpdatedAt: notes.UpdatedAt,
	}
}