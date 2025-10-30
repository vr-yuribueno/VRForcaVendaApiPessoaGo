package endereco

import (
	"errors"
	"strings"
)

var (
	ErrCidadeEmpty   = errors.New("cidade é obrigatória")
	ErrCidadeTooLong = errors.New("cidade não pode exceder 100 caracteres")
)

type Cidade struct {
	value string
}

func NewCidade(value string) (Cidade, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return Cidade{}, ErrCidadeEmpty
	}

	if len(trimmed) > 100 {
		return Cidade{}, ErrCidadeTooLong
	}

	return Cidade{value: trimmed}, nil
}

func (c Cidade) Value() string {
	return c.value
}
