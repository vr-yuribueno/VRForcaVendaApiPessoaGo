package valueobjects

import (
	"errors"
	"regexp"
)

var (
	ErrRazaoSocialEmpty    = errors.New("razão social é obrigatório")
	ErrRazaoSocialTooShort = errors.New("razão social deve ter pelo menos 3 caracteres")
	ErrRazaoSocialTooLong  = errors.New("razão social deve ter no máximo 150 caracteres")
	ErrRazaoSocialInvalid  = errors.New("razão social deve conter caracteres válidos")
)

type RazaoSocial struct {
	value string
}

func NewRazaoSocial(value string) (RazaoSocial, error) {
	var nomeRegex = regexp.MustCompile(`^[a-zA-ZÀ-ÿ\s']+$`)

	if value == "" {
		return RazaoSocial{}, ErrRazaoSocialEmpty
	}

	if len(value) < 3 {
		return RazaoSocial{}, ErrRazaoSocialTooShort
	}
	if len(value) > 150 {
		return RazaoSocial{}, ErrRazaoSocialTooLong
	}

	if !nomeRegex.MatchString(value) {
		return RazaoSocial{}, ErrRazaoSocialInvalid
	}

	return RazaoSocial{value: value}, nil
}

func (r RazaoSocial) Value() string {
	return r.value
}
