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
	ID          string            `json:"id"`
	Nome        string            `json:"nome"`
	Email       string            `json:"email"`
	TipoContato enums.TipoContato `json:"tipo_contato"`
	Telefone    string            `json:"telefone,omitempty"`
	Celular     string            `json:"celular,omitempty"`
	Whatsapp    bool              `json:"whatsapp"`
}
