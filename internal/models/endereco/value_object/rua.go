package endereco

import (
	"errors"
	"strings"
)

var (
	ErrRuaEmpty   = errors.New("rua é obrigatória")
	ErrRuaTooLong = errors.New("rua não pode exceder 200 caracteres")
)

type Rua struct {
	value string
}

func NewRua(value string) (Rua, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return Rua{}, ErrRuaEmpty
	}

	if len(trimmed) > 200 {
		return Rua{}, ErrRuaTooLong
	}

	return Rua{value: trimmed}, nil
}

func (r Rua) Value() string {
	return r.value
}
