package contato

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrTelefoneInvalid = errors.New("telefone com formato inválido. Use (XX) XXXXX-XXXX")
)

type Telefone struct {
	value string
}

func NewTelefone(value string) (Telefone, error) {
	trimmedValue := strings.TrimSpace(value)

	if trimmedValue == "" {
		return Telefone{value: ""}, nil
	}

	telefoneRegex := regexp.MustCompile(`^\(\d{2}\)\s?\d{4,5}-\d{4}$`)
	if !telefoneRegex.MatchString(trimmedValue) {
		return Telefone{}, ErrTelefoneInvalid
	}

	return Telefone{value: trimmedValue}, nil
}

func (t Telefone) Value() string {
	return t.value
}

func (t Telefone) String() string {
	return t.value
}

func (t Telefone) Equals(other Telefone) bool {
	return t.value == other.value
}

func (t Telefone) IsEmpty() bool {
	return t.value == ""
}
