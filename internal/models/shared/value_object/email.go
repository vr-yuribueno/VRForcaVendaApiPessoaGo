package valueobjects

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrEmailEmpty   = errors.New("email é obrigatório")
	ErrEmailInvalid = errors.New("email com formato inválido")
	ErrEmailTooLong = errors.New("email não pode exceder 255 caracteres")
)

type Email struct {
	value string
}

func NewEmail(value string) (Email, error) {
	trimmedValue := strings.TrimSpace(value)
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

	if trimmedValue == "" {
		return Email{}, ErrEmailEmpty
	}

	if !emailRegex.MatchString(trimmedValue) {
		return Email{}, ErrEmailInvalid
	}

	if len(trimmedValue) > 255 {
		return Email{}, ErrEmailTooLong
	}

	return Email{value: trimmedValue}, nil
}

func (e Email) Value() string {
	return e.value
}

func (e Email) String() string {
	return e.value
}

func (e Email) Equals(other Email) bool {
	return e.value == other.value
}
