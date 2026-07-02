package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"warehouse/internal/model"
	"warehouse/internal/response"
	"warehouse/internal/service"
	"warehouse/internal/validate"
)

type WarehouseHandler struct{ svc *service.WarehouseService }

func NewWarehouseHandler(svc *service.WarehouseService) *WarehouseHandler { return &WarehouseHandler{svc} }

func (h *WarehouseHandler) List(w http.ResponseWriter, r *http.Request) {
	whs, err := h.svc.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "warehouses retrieved", whs)
}

func (h *WarehouseHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in model.WarehouseInput
	if !decode(r, &in) {
		badInput(w)
		return
	}
	if errs := validate.Warehouse(in); len(errs) > 0 {
		invalid(w, errs)
		return
	}
	wh, err := h.svc.Create(r.Context(), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusCreated, "branch created", wh)
}

func (h *WarehouseHandler) Update(w http.ResponseWriter, r *http.Request) {
	var in model.WarehouseInput
	if !decode(r, &in) {
		badInput(w)
		return
	}
	if errs := validate.Warehouse(in); len(errs) > 0 {
		invalid(w, errs)
		return
	}
	wh, err := h.svc.Update(r.Context(), chi.URLParam(r, "id"), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "branch updated", wh)
}

func (h *WarehouseHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "branch deleted", nil)
}
