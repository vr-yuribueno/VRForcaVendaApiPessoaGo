package dto

import (
	"time"

	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/application/services/dto"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"
)

type PessoaRequest struct {
	IDTipoContribuinte enums.TipoContribuinte `json:"id_tipo_contribuinte" validate:"required"`
	IDTipoPessoa       enums.TipoPessoa       `json:"id_tipo_pessoa" validate:"required"`
	PessoaFisica       PessoaFisicaRequest    `json:"pessoa_fisica,omitempty"`
	PessoaJuridica     PessoaJuridicaRequest  `json:"pessoa_juridica,omitempty"`
	Enderecos          []dto.EnderecoRequest  `json:"enderecos" validate:"required"`
	Financeiro         dto.FinanceiroRequest  `json:"financeiro" validate:"required"`
	Contatos           []dto.ContatoRequest   `json:"contatos" validate:"required"`
	Cliente            dto.ClienteRequest     `json:"cliente" validate:"required"`
	Ativo              bool                   `json:"ativo" validate:"required"`
	Lojas              []int                  `json:"lojas" validate:"required,dive,gt=0"`
}

type PessoaResponse struct {
	ID                 string                 `json:"id"`
	IDTipoContribuinte enums.TipoContribuinte `json:"id_tipo_contribuinte"`
	IDTipoPessoa       enums.TipoPessoa       `json:"id_tipo_pessoa"`
	PessoaFisica       PessoaFisicaResponse   `json:"pessoa_fisica"`
	PessoaJuridica     PessoaJuridicaResponse `json:"pessoa_juridica"`
	Enderecos          []dto.EnderecoResponse `json:"enderecos"`
	Financeiro         dto.FinanceiroResponse `json:"financeiro"`
	Contatos           []dto.ContatoResponse  `json:"contatos"`
	Cliente            dto.ClienteResponse    `json:"cliente"`
	Ativo              bool                   `json:"ativo"`
	Lojas              []int                  `json:"lojas"`
	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at"`
}
