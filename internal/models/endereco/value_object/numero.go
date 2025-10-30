package endereco

import (
	"errors"
	"strings"
)

var (
	ErrNumeroEmpty   = errors.New("número é obrigatório")
	ErrNumeroTooLong = errors.New("número não pode exceder 20 caracteres")
)

type Numero struct {
	value string
}

func NewNumero(value string) (Numero, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return Numero{}, ErrNumeroEmpty
	}

	if len(trimmed) > 20 {
		return Numero{}, ErrNumeroTooLong
	}

	return Numero{value: trimmed}, nil
}

func (n Numero) Value() string {
	return n.value
}
