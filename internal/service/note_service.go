package service

import (
	"context"
	"errors"
	"github.com/sirupsen/logrus"
	"notes-project/internal/logger"
	"notes-project/internal/mapper"
	"notes-project/internal/models"
	"notes-project/internal/repository"
	"notes-project/internal/repository/postgres"
)

type NoteService struct {
	NoteRepository repository.NoteRepository
}

func NewNoteRepository(repo repository.NoteRepository) NoteService {
	return NoteService{
		NoteRepository: repo,
	}
}

func (s *NoteService) CreateNote(ctx context.Context, input *CreateNote) (*models.CreateNoteResponse, error) {
	logger.Get().Info(ctx, "Создание новой заметки", logrus.Fields{
		"title":   input.Title,
		"content": input.Content,
	})

	noteID, err := s.NoteRepository.CreateNote(ctx, input.Title, input.Content, input.UserID)
	if err != nil {
		logger.Get().Error(ctx, "Ошибка при создании заметки", logrus.Fields{
			"error": err.Error(),
		})
		return nil, err
	}

	logger.Get().Info(ctx, "Заметка успешно создана", logrus.Fields{
		"note_id": noteID,
	})

	return &models.CreateNoteResponse{Data: &models.CreateNoteData{NoteID: noteID}}, nil
}

func (s *NoteService) GetAllNotes(ctx context.Context, userId int) (*models.NoteListResponse, error) {
	logger.Get().Info(ctx, "Получение всех записок", nil)

	notes, err := s.NoteRepository.GetAllNotes(ctx, userId)
	if err != nil {
		logger.Get().Error(ctx, "Ошибка при получении записок", logrus.Fields{
			"error": err.Error(),
		})
		return nil, err
	}

	noteDTOs := make([]models.NoteDTO, len(notes))
	for i, e := range notes {
		noteDTOs[i] = mapper.MapNoteDTOFromNoteDb(e)
	}

	return &models.NoteListResponse{Data: &noteDTOs}, nil
}

func (s *NoteService) GetNoteByID(ctx context.Context, userID, noteID int) (*models.NoteResponse, error) {
	note, err := s.NoteRepository.GetNoteByID(ctx, noteID)
	if err != nil {
		if errors.Is(err, postgres.ErrNoteNotFound) {
			logger.Get().Info(ctx, "Заметка не найдена", logrus.Fields{
				"note_id": noteID,
			})
			return nil, ErrNoteNotFound
		}
		logger.Get().Error(ctx, "Ошибка при получении заметки", logrus.Fields{
			"note_id": noteID,
			"error":   err.Error(),
		})
		return nil, err
	}

	if note.UserID != userID {
		logger.Get().Info(ctx, "Попытка доступа к чужой заметке", logrus.Fields{
			"note_id":  noteID,
			"owner_id": note.UserID,
		})
		return nil, ErrNoteForbidden
	}

	noteDTO := mapper.MapNoteDTOFromNoteDb(*note)
	return &models.NoteResponse{Data: &noteDTO}, nil
}

func (s *NoteService) UpdateNote(ctx context.Context, input *UpdateNote) (*models.OperationResultResponse, error) {
	note, err := s.NoteRepository.GetNoteByID(ctx, input.ID)
	if err != nil {
		if errors.Is(err, postgres.ErrNoteNotFound) {
			logger.Get().Info(ctx, "Заметки для обновления не найдена", logrus.Fields{
				"note_id": input.ID,
			})
			return nil, ErrNoteNotFound
		}
		logger.Get().Error(ctx, "Ошибка при получении заметку перед обновлением", logrus.Fields{
			"note_id": input.ID,
			"error":   err.Error(),
		})
		return nil, err
	}

	if note.UserID != input.UserID {
		logger.Get().Info(ctx, "Попытка обновить чужую заметку", logrus.Fields{
			"note_id":  input.ID,
			"owner_id": note.UserID,
		})
		return nil, ErrNoteForbidden
	}

	err = s.NoteRepository.UpdateNoteByID(ctx, input.ID, input.Title, input.Content)
	if err != nil {
		logger.Get().Error(ctx, "Ошибка при обновлении заметки", logrus.Fields{
			"note_id": input.ID,
			"error":   err.Error(),
		})
		return nil, err
	}

	return &models.OperationResultResponse{Data: &models.OperationResultData{Success: true}}, nil
}

func (s *NoteService) DeleteNote(ctx context.Context, userID, noteID int) (*models.OperationResultResponse, error) {
	note, err := s.NoteRepository.GetNoteByID(ctx, noteID)
	if err != nil {
		if errors.Is(err, postgres.ErrNoteNotFound) {
			logger.Get().Info(ctx, "Заметка для удаления не найдена", logrus.Fields{
				"note_id": noteID,
			})
			return nil, ErrNoteNotFound
		}
		logger.Get().Error(ctx, "Ошибка при получении заметки перед удалением", logrus.Fields{
			"note_id": noteID,
			"error":   err.Error(),
		})
		return nil, err
	}

	if note.UserID != userID {
		logger.Get().Info(ctx, "Попытка удалить чужую заметку", logrus.Fields{
			"note_id":  noteID,
			"owner_id": note.UserID,
		})
		return nil, ErrNoteForbidden
	}

	err = s.NoteRepository.DeleteNoteByID(ctx, noteID)
	if err != nil {
		logger.Get().Error(ctx, "Ошибка при удалении заметки", logrus.Fields{
			"note_id": noteID,
			"error":   err.Error(),
		})
		return nil, err
	}

	logger.Get().Info(ctx, "Заметка успешно удалена", logrus.Fields{
		"note_id": noteID,
	})

	return &models.OperationResultResponse{Data: &models.OperationResultData{Success: true}}, nil
}
