// Package response implements the standard API envelope used by every endpoint.
package response

import (
	"encoding/json"
	"net/http"
)

type Meta struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

type FieldError struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

type envelope struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    any          `json:"data,omitempty"`
	Meta    *Meta        `json:"meta,omitempty"`
	Errors  []FieldError `json:"errors,omitempty"`
}

func write(w http.ResponseWriter, status int, e envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(e)
}

// OK writes a success envelope with data.
func OK(w http.ResponseWriter, status int, msg string, data any) {
	write(w, status, envelope{Success: true, Message: msg, Data: data})
}

// List writes a success envelope with pagination meta.
func List(w http.ResponseWriter, msg string, data any, meta Meta) {
	write(w, http.StatusOK, envelope{Success: true, Message: msg, Data: data, Meta: &meta})
}

// Error writes an error envelope with optional field-level details.
func Error(w http.ResponseWriter, status int, msg string, errs ...FieldError) {
	write(w, status, envelope{Success: false, Message: msg, Errors: errs})
}
