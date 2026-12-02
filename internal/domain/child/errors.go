package child

import (
	"errors"
)

var (
	ErrNotFound          = errors.New("data tidak ditemukan")
	ErrBirthDateConflict = errors.New("tanggal lahir tidak boleh setelah tanggal catatan anak yang paling awal")
	ErrInvalid           = errors.New("periksa kembali data yang diisi")
)
