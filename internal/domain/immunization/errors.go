package immunization

import "errors"

var (
	ErrNotFound = errors.New("data tidak ditemukan")
	ErrInvalid  = errors.New("periksa kembali data yang diisi")
)
