package handler

import (
	"net/http"

	mw "warehouse/internal/middleware"
	"warehouse/internal/model"
	"warehouse/internal/response"
	"warehouse/internal/service"
	"warehouse/internal/validate"
)

type AuthHandler struct{ svc *service.AuthService }

func NewAuthHandler(svc *service.AuthService) *AuthHandler { return &AuthHandler{svc} }

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in model.LoginInput
	if !decode(r, &in) {
		badInput(w)
		return
	}
	if errs := validate.Login(in); len(errs) > 0 {
		invalid(w, errs)
		return
	}
	token, user, err := h.svc.Login(r.Context(), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "login successful", map[string]any{
		"token": token,
		"user":  map[string]string{"id": user.ID, "username": user.Username, "role": user.Role},
	})
}

// Me returns the authenticated user's identity from the token claims.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	u := mw.UserFrom(r.Context())
	response.OK(w, http.StatusOK, "profile retrieved", map[string]string{
		"id": u.ID, "username": u.Username, "role": u.Role,
	})
}
