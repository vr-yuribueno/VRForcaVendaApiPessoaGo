package endereco

import (
	"errors"
)

var (
	ErrIDCidadeInvalid = errors.New("ID da cidade deve ser maior que zero")
)

type IDCidade struct {
	value int
}

func NewIDCidade(value int) (IDCidade, error) {
	if value <= 0 {
		return IDCidade{}, ErrIDCidadeInvalid
	}

	return IDCidade{value: value}, nil
}

func (id IDCidade) Value() int {
	return id.value
}
