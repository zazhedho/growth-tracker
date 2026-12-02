package family

import (
	"errors"
)

var (
	ErrNotFound      = errors.New("data tidak ditemukan")
	ErrInvalid       = errors.New("periksa kembali data yang diisi")
	ErrInvitation    = errors.New("undangan sudah dipakai, kedaluwarsa, atau tidak valid")
	ErrOwnerRemoval  = errors.New("pemilik tidak bisa mengeluarkan diri sendiri")
	ErrOwnerLeave    = errors.New("pemilik harus menghapus keluarga untuk keluar")
	ErrAlreadyMember = errors.New("akun ini sudah tergabung dalam keluarga")
)
