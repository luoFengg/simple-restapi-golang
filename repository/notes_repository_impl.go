package repository

import (
	"belajar-restapi-golang/helper"
	"belajar-restapi-golang/model/domain"
	"context"
	"database/sql"
	"errors"
)

type NotesRepositoryImpl struct {
}

func NewNotesRepository() NotesRepository {
	return &NotesRepositoryImpl{}
}

// Save implements NotesRepository interface
func (repository *NotesRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, notes *domain.Notes) domain.Notes {
	// TODO: Implement save logic
	SQL := "INSERT INTO notes (id, title, body, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)"
	_, err := tx.ExecContext(ctx, SQL, notes.Id, notes.Title, notes.Body, notes.CreatedAt, notes.UpdatedAt)
	helper.PanicIfError(err)

	return *notes
}

// Update implements NotesRepository interface
func (repository *NotesRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, notes *domain.Notes) domain.Notes {
	// TODO: Implement update logic
	// panic("implement me")

	SQL := "UPDATE notes SET title = $1, body = $2, updated_at = $3 WHERE id = $4"
	_, err := tx.ExecContext(ctx, SQL, notes.Title, notes.Body, notes.UpdatedAt, notes.Id)
	helper.PanicIfError(err)

	return *notes
}

// Delete implements NotesRepository interface
func (repository *NotesRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, noteId string) {
	// TODO: Implement delete logic
	SQL := "DELETE FROM notes WHERE id = $1"
	_, err := tx.ExecContext(ctx, SQL, noteId)
	helper.PanicIfError(err)
}

// FindById implements NotesRepository interface
func (repository *NotesRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, noteId string) (domain.Notes, error) {
	// TODO: Implement find by id logic
	SQL := "SELECT id, title, body, created_at, updated_at FROM notes WHERE id = $1"
	row := tx.QueryRowContext(ctx, SQL, noteId)

	notes := domain.Notes{}

	err := row.Scan(&notes.Id, &notes.Title, &notes.Body, &notes.CreatedAt, &notes.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return notes, errors.New("note not found")
		}
		return notes, err
	}
	return notes, nil
}

// FindAll implements NotesRepository interface
func (repository *NotesRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx) []domain.Notes {
	// TODO: Implement find all logic
	SQL := "SELECT id, title, body, created_at, updated_at FROM notes"
	rows, err := tx.QueryContext(ctx, SQL)
	helper.PanicIfError(err)
	defer rows.Close()
	

	var notes []domain.Notes
	for rows.Next() {
		note := domain.Notes{}
		err := rows.Scan(&note.Id, &note.Title, &note.Body, &note.CreatedAt, &note.UpdatedAt)
		helper.PanicIfError(err)
		notes = append(notes, note)
	}
	return notes
}