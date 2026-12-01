package family

import (
	"errors"
)

var (
	ErrNotFound      = errors.New("data tidak ditemukan")
	ErrInvalid       = errors.New("periksa kembali data yang diisi")
	ErrInvitation    = errors.New("undangan sudah dipakai, kedaluwarsa, atau tidak valid")
	ErrAlreadyMember = errors.New("akun ini sudah tergabung dalam keluarga")
)
