package cliente

import (
	"errors"

	valueobjectscliente "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/cliente/value_object"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/shared/value_object"
)

type TipoCliente struct {
	id         valueobjects.ID
	normal     valueobjectscliente.Normal
	consumidor valueobjectscliente.Consumidor
}

func (tc *TipoCliente) ID() valueobjects.ID {
	return tc.id
}

func (tc *TipoCliente) Normal() valueobjectscliente.Normal {
	return tc.normal
}

func (tc *TipoCliente) Consumidor() valueobjectscliente.Consumidor {
	return tc.consumidor
}

func NewTipoCliente(normal, consumidor bool) (*TipoCliente, error) {
	normalVO, err := valueobjectscliente.NewNormal(normal)
	if err != nil {
		return nil, err
	}

	consumidorVO, err := valueobjectscliente.NewConsumidor(consumidor)
	if err != nil {
		return nil, err
	}

	tipoCliente := &TipoCliente{
		id:         valueobjects.GenerateID(),
		normal:     normalVO,
		consumidor: consumidorVO,
	}

	if err := tipoCliente.validate(); err != nil {
		return nil, err
	}

	return tipoCliente, nil
}

func (tc *TipoCliente) validate() error {
	if !tc.normal.Value() && !tc.consumidor.Value() {
		return errors.New("pelo menos um tipo de cliente deve ser definido")
	}

	if tc.normal.Value() && tc.consumidor.Value() {
		return errors.New("cliente não pode ser normal e consumidor ao mesmo tempo")
	}

	return nil
}

func (tc *TipoCliente) IsNormal() bool {
	return tc.normal.Value()
}

func (tc *TipoCliente) IsConsumidor() bool {
	return tc.consumidor.Value()
}

func (tc *TipoCliente) Validate() error {
	return tc.validate()
}
