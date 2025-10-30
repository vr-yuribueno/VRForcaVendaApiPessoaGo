package financeiro

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrFavorecidoEmpty   = errors.New("favorecido é obrigatório")
	ErrFavorecidoTooLong = errors.New("favorecido não pode exceder 100 caracteres")
	ErrFavorecidoInvalid = errors.New("favorecido deve conter apenas letras e espaços")
)

type Favorecido struct {
	value string
}

func NewFavorecido(value string) (Favorecido, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return Favorecido{}, ErrFavorecidoEmpty
	}

	if len(trimmed) > 100 {
		return Favorecido{}, ErrFavorecidoTooLong
	}

	if !regexp.MustCompile(`^[a-zA-ZÀ-ÿ\s]+$`).MatchString(trimmed) {
		return Favorecido{}, ErrFavorecidoInvalid
	}

	return Favorecido{value: trimmed}, nil
}

func (f Favorecido) Value() string {
	return f.value
}
