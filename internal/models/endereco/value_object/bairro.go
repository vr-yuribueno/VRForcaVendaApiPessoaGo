package endereco

import (
	"errors"
	"strings"
)

var (
	ErrBairroEmpty   = errors.New("bairro é obrigatório")
	ErrBairroTooLong = errors.New("bairro não pode exceder 100 caracteres")
)

type Bairro struct {
	value string
}

func NewBairro(value string) (Bairro, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return Bairro{}, ErrBairroEmpty
	}

	if len(trimmed) > 100 {
		return Bairro{}, ErrBairroTooLong
	}

	return Bairro{value: trimmed}, nil
}

func (b Bairro) Value() string {
	return b.value
}
