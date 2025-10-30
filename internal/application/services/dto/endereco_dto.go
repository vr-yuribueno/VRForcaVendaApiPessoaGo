package dto

import "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"

type EnderecoRequest struct {
	Rua              string             `json:"rua" validate:"required"`
	CEP              string             `json:"cep" validate:"required"`
	Numero           string             `json:"numero" validate:"required"`
	Complemento      string             `json:"complemento,omitempty"`
	Bairro           string             `json:"bairro" validate:"required"`
	IDCidade         int                `json:"id_cidade" validate:"required"`
	Cidade           string             `json:"cidade" validate:"required"`
	IDEstado         int                `json:"id_estado" validate:"required"`
	TipoEndereco     enums.TipoEndereco `json:"tipo_endereco" validate:"required"`
	IdRegiaoTrabalho int                `json:"id_regiao_trabalho,omitempty" validate:"omitempty,gt=0"`
}

type EnderecoResponse struct {
	ID               string             `json:"id"`
	Rua              string             `json:"rua"`
	CEP              string             `json:"cep"`
	Numero           string             `json:"numero"`
	Complemento      string             `json:"complemento,omitempty"`
	Bairro           string             `json:"bairro"`
	IDCidade         int                `json:"id_cidade"`
	Cidade           string             `json:"cidade"`
	IDEstado         int                `json:"id_estado"`
	TipoEndereco     enums.TipoEndereco `json:"tipo_endereco"`
	IdRegiaoTrabalho int                `json:"id_regiao_trabalho,omitempty"`
}
