package valueobjects

import (
	"errors"
	"regexp"
)

var (
	ErrInscricaoEstadualEmpty    = errors.New("inscrição estadual é obrigatório")
	ErrInscricaoEstadualTooShort = errors.New("inscrição estadual deve ter pelo menos 8 caracteres")
	ErrInscricaoEstadualTooLong  = errors.New("inscrição estadual deve ter no máximo 15 caracteres")
	ErrInscricaoEstadualInvalid  = errors.New("inscrição estadual deve conter caracteres válidos")
)

type InscricaoEstadual struct {
	value string
}

func NewInscricaoEstadual(value string) (InscricaoEstadual, error) {
	var nomeRegex = regexp.MustCompile(`^[a-zA-ZÀ-ÿ\s']+$`)

	if value == "" {
		return InscricaoEstadual{}, ErrInscricaoEstadualEmpty
	}

	if len(value) < 8 {
		return InscricaoEstadual{}, ErrInscricaoEstadualTooShort
	}
	if len(value) > 15 {
		return InscricaoEstadual{}, ErrInscricaoEstadualTooLong
	}

	if !nomeRegex.MatchString(value) {
		return InscricaoEstadual{}, ErrInscricaoEstadualInvalid
	}

	return InscricaoEstadual{value: value}, nil
}

func (i InscricaoEstadual) Value() string {
	return i.value
}
