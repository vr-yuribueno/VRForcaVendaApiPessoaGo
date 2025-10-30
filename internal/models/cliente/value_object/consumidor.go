package valueobjects

import (
	"errors"
)

var (
	ErrConsumidorInvalid = errors.New("valor consumidor deve ser verdadeiro ou falso")
)

type Consumidor struct {
	value bool
}

func NewConsumidor(value bool) (Consumidor, error) {

	if value != true && value != false {
		return Consumidor{}, ErrConsumidorInvalid
	}

	return Consumidor{value: value}, nil
}

func (c Consumidor) Value() bool {
	return c.value
}

func (c Consumidor) Equals(other Consumidor) bool {
	return c.value == other.value
}

func (c Consumidor) String() string {
	if c.value {
		return "true"
	}
	return "false"
}
