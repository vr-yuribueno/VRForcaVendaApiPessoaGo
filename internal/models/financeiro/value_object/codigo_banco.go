package financeiro

import (
	"errors"
)

var (
	ErrCodigoBancoInvalid = errors.New("código do banco deve ser maior que zero")
)

type CodigoBanco struct {
	value int
}

func NewCodigoBanco(value int) (CodigoBanco, error) {
	if value <= 0 {
		return CodigoBanco{}, ErrCodigoBancoInvalid
	}

	return CodigoBanco{value: value}, nil
}

func (c CodigoBanco) Value() int {
	return c.value
}
