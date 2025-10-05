package web

import "time"

type NotesUpdateRequest struct {
	Id        string `validate:"required"`
	Title     string `validate:"required" json:"title"`
	Body      string `validate:"required" json:"body"`
	UpdatedAt time.Time `json:"updated_at"`
}