package cliente

import (
	"errors"
	valueobjects "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/shared/value_object"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"
)

type Cliente struct {
	ID           valueobjects.ID
	OrgaoPublico enums.OrgaoPublico
	TipoCliente  *TipoCliente
}

func NewCliente(orgaoPublico enums.OrgaoPublico, tipoCliente *TipoCliente) (*Cliente, error) {
	if tipoCliente == nil {
		return nil, errors.New("tipo de cliente não pode ser nulo")
	}

	if err := tipoCliente.Validate(); err != nil {
		return nil, err
	}

	return &Cliente{
		ID:           valueobjects.GenerateID(),
		OrgaoPublico: orgaoPublico,
		TipoCliente:  tipoCliente,
	}, nil
}
