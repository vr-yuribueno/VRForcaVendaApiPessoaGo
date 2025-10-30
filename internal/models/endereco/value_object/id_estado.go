package endereco

import (
	"errors"
)

var (
	ErrIDEstadoInvalid = errors.New("ID do estado deve ser maior que zero")
)

type IDEstado struct {
	value int
}

func NewIDEstado(value int) (IDEstado, error) {
	if value <= 0 {
		return IDEstado{}, ErrIDEstadoInvalid
	}

	return IDEstado{value: value}, nil
}

func (id IDEstado) Value() int {
	return id.value
}
