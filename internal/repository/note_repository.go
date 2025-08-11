package repository

import (
	"context"
	"notes-project/internal/models"
)

type NoteRepository interface {
	CreateNote(ctx context.Context, title, content string, userID int) (int, error)
	GetAllNotes(ctx context.Context, userID int) ([]models.NotesDB, error)
	GetNoteByID(ctx context.Context, noteID int) (*models.NotesDB, error)
	UpdateNoteByID(ctx context.Context, id int, title, content string) error
	DeleteNoteByID(ctx context.Context, id int) error
}
