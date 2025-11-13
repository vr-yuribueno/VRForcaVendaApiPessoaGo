package dto

import "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"

type ContatoRequest struct {
	Nome        string            `json:"nome" validate:"required"`
	Email       string            `json:"email" validate:"required,email"`
	TipoContato enums.TipoContato `json:"tipo_contato" validate:"required"`
	Telefone    string            `json:"telefone,omitempty"`
	Celular     string            `json:"celular,omitempty"`
	Whatsapp    bool              `json:"whatsapp,omitempty"`
}

type ContatoResponse struct {
	ID          string            `json:"id" db:"id"`
	Nome        string            `json:"nome" db:"nome"`
	Email       string            `json:"email" db:"email"`
	TipoContato enums.TipoContato `json:"tipo_contato" db:"tipo_contato"`
	Telefone    string            `json:"telefone,omitempty" db:"telefone"`
	Celular     string            `json:"celular,omitempty" db:"celular"`
	Whatsapp    bool              `json:"whatsapp" db:"whatsapp"`
	IDPessoa    int               `json:"id_pessoa,omitempty" db:"idpessoa"`
}
