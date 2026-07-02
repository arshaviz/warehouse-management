package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"warehouse/internal/model"
	"warehouse/internal/response"
	"warehouse/internal/service"
	"warehouse/internal/validate"
)

type ItemHandler struct{ svc *service.ItemService }

func NewItemHandler(svc *service.ItemService) *ItemHandler { return &ItemHandler{svc} }

func (h *ItemHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit := pagination(r)
	q := r.URL.Query()
	f := model.ItemFilter{
		Category: q.Get("category"),
		Search:   q.Get("search"),
		Sort:     q.Get("sort"),
		LowStock: q.Get("low_stock") == "true",
		Page:     page,
		Limit:    limit,
	}
	items, total, err := h.svc.List(r.Context(), f)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.List(w, "items retrieved", items, response.Meta{Page: page, Limit: limit, Total: total})
}

func (h *ItemHandler) Stats(w http.ResponseWriter, r *http.Request) {
	st, err := h.svc.Stats(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "stats retrieved", st)
}

func (h *ItemHandler) Get(w http.ResponseWriter, r *http.Request) {
	it, err := h.svc.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "item retrieved", it)
}

func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in model.ItemInput
	if !decode(r, &in) {
		badInput(w)
		return
	}
	if errs := validate.Item(in); len(errs) > 0 {
		invalid(w, errs)
		return
	}
	it, err := h.svc.Create(r.Context(), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusCreated, "item created", it)
}

func (h *ItemHandler) Update(w http.ResponseWriter, r *http.Request) {
	var in model.ItemInput
	if !decode(r, &in) {
		badInput(w)
		return
	}
	if errs := validate.Item(in); len(errs) > 0 {
		invalid(w, errs)
		return
	}
	it, err := h.svc.Update(r.Context(), chi.URLParam(r, "id"), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "item updated", it)
}

func (h *ItemHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "item deleted", nil)
}
