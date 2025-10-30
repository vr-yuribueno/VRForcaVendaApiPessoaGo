package endereco

import (
	"errors"
	"strings"
)

type Complemento struct {
	value string
}

var (
	ErrComplementoTooLong = errors.New("complemento não pode exceder 100 caracteres")
)

func NewComplemento(value string) (Complemento, error) {
	trimmed := strings.TrimSpace(value)

	if len(trimmed) > 100 {
		return Complemento{}, ErrComplementoTooLong
	}

	return Complemento{value: trimmed}, nil
}

func (c Complemento) Value() string {
	return c.value
}

func (c Complemento) IsEmpty() bool {
	return c.value == ""
}
