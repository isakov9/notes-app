package dependencies

import (
	"notes-project/internal/config"
	"notes-project/internal/repository"
	"notes-project/internal/service"
	"notes-project/pkg/auth"
)

type Dependencies struct {
	Config          *config.Config
	TokenManager    auth.TokenManager
	UserRepository  repository.UserRepository
	NotesRepository repository.NoteRepository
	UserService     service.UserService
	NoteService     service.NoteService
}

func New(
	config *config.Config,
	tokenManager auth.TokenManager,
	userRepo repository.UserRepository,
	noteRepo repository.NoteRepository,
	userService service.UserService,
	noteService service.NoteService) *Dependencies {

	return &Dependencies{
		Config:          config,
		TokenManager:    tokenManager,
		UserRepository:  userRepo,
		NotesRepository: noteRepo,
		UserService:     userService,
		NoteService:     noteService,
	}
}
