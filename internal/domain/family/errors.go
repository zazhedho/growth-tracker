package family

import (
	"errors"
)

var (
	ErrInvitation    = errors.New("undangan sudah dipakai, kedaluwarsa, atau tidak valid")
	ErrAlreadyMember = errors.New("akun ini sudah tergabung dalam keluarga")
)
