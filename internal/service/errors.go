package service

import "errors"

var (
	ErrNoteNotFound  = errors.New("Заметка не найдена")
	ErrNoteForbidden = errors.New("Заметка недоступна для этого пользователя")
)
