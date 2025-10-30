package contato

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrCelularInvalid = errors.New("celular com formato inválido. Use (XX) 9XXXX-XXXX")
)

type Celular struct {
	value string
}

func NewCelular(value string) (Celular, error) {
	trimmedValue := strings.TrimSpace(value)

	if trimmedValue == "" {
		return Celular{value: ""}, nil
	}

	celularRegex := regexp.MustCompile(`^\(\d{2}\)\s?\d{5}-\d{4}$`)
	if !celularRegex.MatchString(trimmedValue) {
		return Celular{}, ErrCelularInvalid
	}

	return Celular{value: trimmedValue}, nil
}

func (c Celular) Value() string {
	return c.value
}

func (c Celular) String() string {
	return c.value
}

func (c Celular) Equals(other Celular) bool {
	return c.value == other.value
}

func (c Celular) IsEmpty() bool {
	return c.value == ""
}
