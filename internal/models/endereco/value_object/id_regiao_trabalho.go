package endereco

import (
	"errors"
	"fmt"
)

var (
	ErrIdRegiaoTrabalhoInvalido = errors.New("ID da região de trabalho deve ser um valor positivo")
)

type IdRegiaoTrabalho struct {
	value *int
}

func NewIdRegiaoTrabalho(value *int) (IdRegiaoTrabalho, error) {
	if value == nil {
		return IdRegiaoTrabalho{value: nil}, nil
	}

	if *value <= 0 {
		return IdRegiaoTrabalho{}, ErrIdRegiaoTrabalhoInvalido
	}

	valueCopy := *value
	return IdRegiaoTrabalho{value: &valueCopy}, nil
}

func NewIdRegiaoTrabalhoFromInt(value int) (IdRegiaoTrabalho, error) {
	if value <= 0 {
		return IdRegiaoTrabalho{}, ErrIdRegiaoTrabalhoInvalido
	}

	return IdRegiaoTrabalho{value: &value}, nil
}

func (i IdRegiaoTrabalho) Value() *int {
	if i.value == nil {
		return nil
	}
	valueCopy := *i.value
	return &valueCopy
}

func (i IdRegiaoTrabalho) Int() int {
	if i.value == nil {
		return 0
	}
	return *i.value
}

func (i IdRegiaoTrabalho) String() string {
	if i.value == nil {
		return "não definido"
	}
	return fmt.Sprintf("%d", *i.value)
}

func (i IdRegiaoTrabalho) IsSet() bool {
	return i.value != nil
}

func (i IdRegiaoTrabalho) Equals(other IdRegiaoTrabalho) bool {
	if i.value == nil && other.value == nil {
		return true
	}
	if i.value == nil || other.value == nil {
		return false
	}
	return *i.value == *other.value
}
