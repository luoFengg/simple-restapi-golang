package repository

import (
	"belajar-restapi-golang/model/domain"
	"context"
	"database/sql"
)

type NotesRepository interface {
	Save(ctx context.Context, tx *sql.Tx, notes *domain.Notes) domain.Notes
	Update(ctx context.Context, tx *sql.Tx, notes *domain.Notes) domain.Notes
	Delete(ctx context.Context, tx *sql.Tx, noteId string)
	FindById(ctx context.Context, tx *sql.Tx, noteId string) (domain.Notes, error)
	FindAll(ctx context.Context, tx *sql.Tx) []domain.Notes
}