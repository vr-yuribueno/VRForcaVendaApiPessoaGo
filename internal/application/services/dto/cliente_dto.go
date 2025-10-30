package dto

import (
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"
)

type ClienteRequest struct {
	OrgaoPublico enums.OrgaoPublico  `json:"orgao_publico" validate:"required"`
	TipoCliente  TipoClienteRequest `json:"tipo_cliente" validate:"required"`
}

type TipoClienteRequest struct {
	Normal     bool `json:"normal" validate:"required"`
	Consumidor bool `json:"consumidor" validate:"required"`
}

type ClienteResponse struct {
	ID           string               `json:"id"`
	OrgaoPublico enums.OrgaoPublico   `json:"orgao_publico"`
	TipoCliente  TipoClienteResponse `json:"tipo_cliente"`
}

type TipoClienteResponse struct {
	ID         string `json:"id"`
	Normal     bool   `json:"normal"`
	Consumidor bool   `json:"consumidor"`
}
