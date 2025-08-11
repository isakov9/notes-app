package mapper

import "notes-project/internal/models"

func MapNoteDTOFromNoteDb(db models.NotesDB) models.NoteDTO {
	dto := models.NoteDTO{
		ID:        db.ID,
		Title:     db.Title,
		Content:   db.Content,
		CreatedAt: db.CreatedAt,
		UpdatedAt: db.UpdatedAt,
	}
	return dto
}
