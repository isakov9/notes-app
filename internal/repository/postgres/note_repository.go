package postgres

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"notes-project/internal/models"
	"notes-project/internal/repository"
)

type NoteRepository struct {
	Repository
}

func NewNoteRepository(connector *DBConnector) repository.NoteRepository {
	return &NoteRepository{Repository{pool: connector.Pool}}
}

func scanNoteRow(row pgx.Row) (*models.NotesDB, error) {
	var note models.NotesDB

	if err := row.Scan(
		&note.ID,
		&note.Title,
		&note.Content,
		&note.CreatedAt,
		&note.UpdatedAt,
		&note.UserID,
	); err != nil {
		return nil, err
	}

	return &note, nil
}

func scanNoteListRow(rows pgx.Rows) ([]models.NotesDB, error) {
	var items []models.NotesDB
	for rows.Next() {
		var note models.NotesDB

		err := rows.Scan(
			&note.ID,
			&note.Title,
			&note.Content,
			&note.CreatedAt,
			&note.UpdatedAt,
			&note.UserID,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, note)
	}
	return items, nil
}

func (r *NoteRepository) CreateNote(ctx context.Context, title, content string, userID int) (int, error) {
	query := `
		INSERT INTO app.notes(title, content, user_id)
		VALUES ($1, $2, $3)
		RETURNING id;
	`
	var noteID int
	err := r.pool.QueryRow(ctx, query, title, content, userID).Scan(&noteID)
	if err != nil {
		return 0, ErrCreateNote
	}
	return noteID, nil
}

func (r *NoteRepository) GetAllNotes(ctx context.Context, userID int) ([]models.NotesDB, error) {
	query := `
		SELECT
		    id, 
		    title, 
		    content, 
		    created_at,
		    updated_at, 
		    user_id
		FROM app.notes
		WHERE user_id = $1;
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, ErrSelect
	}
	notes, err := scanNoteListRow(rows)
	if err != nil {
		return nil, ErrSelect
	}
	return notes, nil
}

func (r *NoteRepository) GetNoteByID(ctx context.Context, noteID int) (*models.NotesDB, error) {
	query := `
		SELECT
		    id, 
		    title, 
		    content, 
		    created_at,
		    updated_at, 
		    user_id
		FROM app.notes
		WHERE id = $1;
	`
	row := r.pool.QueryRow(ctx, query, noteID)
	note, err := scanNoteRow(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNoteNotFound
		}
		return nil, ErrSelect
	}
	return note, nil
}

func (r *NoteRepository) UpdateNoteByID(ctx context.Context, id int, title, content string) error {
	query := `
		UPDATE app.notes
		SET title = $1,
			content = $2
		WHERE id = $3;
	`
	tag, err := r.pool.Exec(ctx, query, title, content, id)
	if err != nil {
		return ErrUpdateNote
	}
	rows := tag.RowsAffected()
	if rows == 0 {
		return ErrNoteNotFound
	}

	return nil
}

func (r *NoteRepository) DeleteNoteByID(ctx context.Context, id int) error {
	query := `
		DELETE FROM app.notes
		WHERE id = $1;
	`
	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return ErrDeleteNote
	}
	if tag.RowsAffected() == 0 {
		return ErrNoteNotFound
	}

	return nil
}
