package model

import "errors"

type ErrorResponse struct {
	Error string `json:"error"`
}

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrConflict     = errors.New("resource conflict")
	ErrNotFound     = errors.New("resource not found")
	ErrConflict     = errors.New("conflict")
)
