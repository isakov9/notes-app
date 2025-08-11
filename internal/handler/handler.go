package handler

import (
	"github.com/go-chi/chi/v5"
	"notes-project/internal/dependencies"
)

type Handler struct {
	deps *dependencies.Dependencies
}

func New(deps *dependencies.Dependencies) *Handler {
	return &Handler{
		deps: deps,
	}
}

func (h *Handler) GetRouter() chi.Router {
	r := chi.NewRouter()

	r.Use(h.corsMiddleware())
	r.Use(h.commonWare)
	r.Use(h.handlerLogger)

	r.Route("/", func(r chi.Router) {
		r.Post("/sign-in", h.PostSignIn)
		r.Post("/login", h.PostLogin)
	})

	r.With(h.jwtAuthMiddleware).Group(func(r chi.Router) {
		r.Get("/notes", h.GetAllNotes)
		r.Get("/notes/{id}", h.GetNotesByID)
		r.Post("/notes", h.PostCreateNote)
		r.Put("/notes/{id}", h.PutUpdateNote)
		r.Delete("/notes/{id}", h.DeleteNote)
	})
	return r
}
