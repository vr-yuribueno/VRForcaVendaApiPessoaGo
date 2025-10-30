package valueobjects

import (
	"errors"
	"regexp"
)

var (
	ErrNomeFantasiaEmpty   = errors.New("nome fantasia é obrigatório")
	ErrNomeFantasiaTooLong = errors.New("nome fantasia deve ter no máximo 55 caracteres")
	ErrNomeFantasiaInvalid = errors.New("nome fantasia deve conter caracteres válidos")
)

type NomeFantasia struct {
	value string
}

func NewNomeFantasia(value string) (NomeFantasia, error) {
	var nomeRegex = regexp.MustCompile(`^[a-zA-ZÀ-ÿ\s']+$`)

	if value == "" {
		return NomeFantasia{}, ErrNomeFantasiaEmpty
	}

	if len(value) > 55 {
		return NomeFantasia{}, ErrNomeFantasiaTooLong
	}

	if !nomeRegex.MatchString(value) {
		return NomeFantasia{}, ErrNomeFantasiaInvalid
	}

	return NomeFantasia{value: value}, nil
}

func (n NomeFantasia) Value() string {
	return n.value
}
