package valueobjects

import (
	"errors"
)

var (
	ErrNormalInvalid = errors.New("valor normal deve ser verdadeiro ou falso")
)

type Normal struct {
	value bool
}

func NewNormal(value bool) (Normal, error) {
	if value != true && value != false {
		return Normal{}, ErrNormalInvalid
	}

	return Normal{value: value}, nil
}

func (n Normal) Value() bool {
	return n.value
}

func (n Normal) Equals(other Normal) bool {
	return n.value == other.value
}

func (n Normal) String() string {
	if n.value {
		return "true"
	}
	return "false"
}
