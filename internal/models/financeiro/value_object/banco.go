package financeiro

import (
	"errors"
	"strings"
)

var (
	ErrBancoEmpty   = errors.New("banco é obrigatório")
	ErrBancoTooLong = errors.New("banco não pode exceder 100 caracteres")
)

type Banco struct {
	value string
}

func NewBanco(value string) (Banco, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return Banco{}, ErrBancoEmpty
	}

	if len(trimmed) > 100 {
		return Banco{}, ErrBancoTooLong
	}

	return Banco{value: trimmed}, nil
}

func (b Banco) Value() string {
	return b.value
}
