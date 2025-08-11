package handler

import (
	"github.com/go-chi/render"
	"net/http"
	"notes-project/internal/errorcodes"
	"notes-project/internal/httpx"
	"notes-project/internal/service"
)

func (h *Handler) PostSignIn(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	ctx := r.Context()

	var SignIn LoginInRequset

	if err := httpx.DecodeAndValidateBody(w, r, &SignIn); err != nil {
		return
	}

	input := service.SignIn{
		UserName: SignIn.Username,
		Password: SignIn.Username,
	}

	response, err := h.deps.UserService.SignIn(ctx, input)

	if err != nil {
		errorcodes.SendErrorJSON(w, r, http.StatusInternalServerError, err)
		return
	}
	render.JSON(w, r, response)
}

func (h *Handler) PostLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	ctx := r.Context()

	var signIn LoginInRequset
	if err := httpx.DecodeAndValidateBody(w, r, &signIn); err != nil {
		return
	}
	input := service.Login{
		UserName: signIn.Username,
		Password: signIn.Password,
	}
	response, err := h.deps.UserService.Login(ctx, input)
	if err != nil {
		errorcodes.SendErrorJSON(w, r, http.StatusInternalServerError, err)
		return
	}
	render.JSON(w, r, response)
}
