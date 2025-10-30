package dto

import "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"

type PessoaJuridicaResponse struct {
	ID                string                 `json:"id"`
	RazaoSocial       string                 `json:"razao_social"`
	NomeFantasia      string                 `json:"nome_fantasia"`
	CNPJ              string                 `json:"cnpj"`
	RegimeTributario  enums.RegimeTributario `json:"regime_tributario"`
	InscricaoEstadual string                 `json:"inscricao_estadual,omitempty"`
}

type PessoaJuridicaRequest struct {
	RazaoSocial       string                 `json:"razao_social" validate:"required"`
	NomeFantasia      string                 `json:"nome_fantasia" validate:"required"`
	CNPJ              string                 `json:"cnpj" validate:"required"`
	RegimeTributario  enums.RegimeTributario `json:"regime_tributario" validate:"required"`
	InscricaoEstadual string                 `json:"inscricao_estadual,omitempty"`
}
