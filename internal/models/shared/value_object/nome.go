package valueobjects

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
)

var (
	ErrNomeEmpty      = errors.New("nome é obrigatório")
	ErrNomeTooShort   = errors.New("nome deve ter pelo menos 2 caracteres")
	ErrNomeTooLong    = errors.New("nome deve ter no máximo 100 caracteres")
	ErrNomeInvalid    = errors.New("nome contém caracteres inválidos")
	ErrNomeSingleWord = errors.New("nome deve conter pelo menos nome e sobrenome")
)

type Nome struct {
	value string
}

var nomeRegex = regexp.MustCompile(`^[a-zA-ZÀ-ÿ\s']+$`)

func NewNome(value string) (Nome, error) {
	if value == "" {
		return Nome{}, ErrNomeEmpty
	}

	cleanValue := strings.TrimSpace(value)

	if len(cleanValue) < 2 {
		return Nome{}, ErrNomeTooShort
	}

	if len(cleanValue) > 100 {
		return Nome{}, ErrNomeTooLong
	}

	if !nomeRegex.MatchString(cleanValue) {
		return Nome{}, ErrNomeInvalid
	}

	words := strings.Fields(cleanValue)
	if len(words) < 2 {
		return Nome{}, ErrNomeSingleWord
	}

	capitalized := capitalizeName(cleanValue)

	return Nome{value: capitalized}, nil
}

func (n Nome) Value() string {
	return n.value
}

func (n Nome) String() string {
	return n.value
}

func (n Nome) Equals(other Nome) bool {
	return n.value == other.value
}

func (n Nome) IsEmpty() bool {
	return n.value == ""
}

func capitalizeName(name string) string {
	words := strings.Fields(name)
	for i, word := range words {
		if word == "" {
			continue
		}

		runes := []rune(word)
		runes[0] = unicode.ToUpper(runes[0])
		for j := 1; j < len(runes); j++ {
			runes[j] = unicode.ToLower(runes[j])
		}
		words[i] = string(runes)
	}
	return strings.Join(words, " ")
}
