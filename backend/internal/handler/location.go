package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"warehouse/internal/model"
	"warehouse/internal/response"
	"warehouse/internal/service"
	"warehouse/internal/validate"
)

type LocationHandler struct{ svc *service.LocationService }

func NewLocationHandler(svc *service.LocationService) *LocationHandler { return &LocationHandler{svc} }

func (h *LocationHandler) List(w http.ResponseWriter, r *http.Request) {
	locs, err := h.svc.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "locations retrieved", locs)
}

func (h *LocationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in model.LocationInput
	if !decode(r, &in) {
		badInput(w)
		return
	}
	if errs := validate.Location(in); len(errs) > 0 {
		invalid(w, errs)
		return
	}
	l, err := h.svc.Create(r.Context(), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusCreated, "location created", l)
}

func (h *LocationHandler) Update(w http.ResponseWriter, r *http.Request) {
	var in model.LocationInput
	if !decode(r, &in) {
		badInput(w)
		return
	}
	if errs := validate.Location(in); len(errs) > 0 {
		invalid(w, errs)
		return
	}
	l, err := h.svc.Update(r.Context(), chi.URLParam(r, "id"), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "location updated", l)
}

func (h *LocationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "location deleted", nil)
}
