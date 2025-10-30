package contato

import (
	"errors"
)

var (
	ErrWhatsappRequiresCelular = errors.New("whatsapp requer um número de celular")
)

type Whatsapp struct {
	value bool
}

func NewWhatsapp(value bool, celular Celular) (Whatsapp, error) {
	if value && celular.IsEmpty() {
		return Whatsapp{}, ErrWhatsappRequiresCelular
	}

	return Whatsapp{value: value}, nil
}

func (w Whatsapp) Value() bool {
	return w.value
}

func (w Whatsapp) String() string {
	if w.value {
		return "true"
	}
	return "false"
}

func (w Whatsapp) Equals(other Whatsapp) bool {
	return w.value == other.value
}
