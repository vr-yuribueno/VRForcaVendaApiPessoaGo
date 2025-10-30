package contato

import (
	"fmt"

	valueobjectscontato "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/contato/value_object"
	valueobjects "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/shared/value_object"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"
)

type Contato struct {
	ID          valueobjects.ID
	Nome        valueobjects.Nome
	Email       valueobjects.Email
	TipoContato enums.TipoContato
	Telefone    valueobjectscontato.Telefone
	Celular     valueobjectscontato.Celular
	Whatsapp    valueobjectscontato.Whatsapp
	Pessoa      valueobjects.ID
}

func NewContato(nome, email string, tipoContato enums.TipoContato, telefone, celular string, whatsapp bool) (*Contato, error) {
	createVO := func(createFunc func(string) (any, error), value string, fieldName string) (any, error) {
		result, err := createFunc(value)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fieldName, err)
		}
		return result, nil
	}

	nomeVO, err := createVO(func(s string) (any, error) { return valueobjects.NewNome(s) }, nome, "nome")
	if err != nil {
		return nil, err
	}

	emailVO, err := createVO(func(s string) (any, error) { return valueobjects.NewEmail(s) }, email, "email")
	if err != nil {
		return nil, err
	}

	telefoneVO, err := createVO(func(s string) (any, error) { return valueobjectscontato.NewTelefone(s) }, telefone, "telefone")
	if err != nil {
		return nil, err
	}

	celularVO, err := createVO(func(s string) (any, error) { return valueobjectscontato.NewCelular(s) }, celular, "celular")
	if err != nil {
		return nil, err
	}

	celularTyped := celularVO.(valueobjectscontato.Celular)
	whatsappVO, err := valueobjectscontato.NewWhatsapp(whatsapp, celularTyped)
	if err != nil {
		return nil, fmt.Errorf("whatsapp: %w", err)
	}

	return &Contato{
		ID:          valueobjects.GenerateID(),
		Nome:        nomeVO.(valueobjects.Nome),
		Email:       emailVO.(valueobjects.Email),
		TipoContato: tipoContato,
		Telefone:    telefoneVO.(valueobjectscontato.Telefone),
		Celular:     celularTyped,
		Whatsapp:    whatsappVO,
	}, nil
}
