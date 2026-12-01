package apperror

import "errors"

var (
	ErrNotFound   = errors.New("data tidak ditemukan")
	ErrBadRequest = errors.New("request tidak valid")
)