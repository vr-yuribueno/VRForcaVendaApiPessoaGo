package endereco

import (
	"fmt"

	valueobjectsendereco "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/endereco/value_object"
	valueobjects "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/shared/value_object"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"
)

type Endereco struct {
	ID               valueobjects.ID
	Rua              valueobjectsendereco.Rua
	CEP              valueobjectsendereco.CEP
	Numero           valueobjectsendereco.Numero
	Complemento      valueobjectsendereco.Complemento
	Bairro           valueobjectsendereco.Bairro
	IDCidade         valueobjectsendereco.IDCidade
	Cidade           valueobjectsendereco.Cidade
	IDEstado         valueobjectsendereco.IDEstado
	TipoEndereco     enums.TipoEndereco
	IdRegiaoTrabalho valueobjectsendereco.IdRegiaoTrabalho
}

func NewEndereco(rua, cep, numero, complemento, bairro, cidade string, idCidade int, idEstado int, tipoEndereco enums.TipoEndereco) (*Endereco, error) {
	createVOString := func(createFunc func(string) (any, error), value string, fieldName string) (any, error) {
		result, err := createFunc(value)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fieldName, err)
		}
		return result, nil
	}

	createVOInt := func(createFunc func(int) (any, error), value int, fieldName string) (any, error) {
		result, err := createFunc(value)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fieldName, err)
		}
		return result, nil
	}

	ruaVO, err := createVOString(func(s string) (any, error) { return valueobjectsendereco.NewRua(s) }, rua, "rua")
	if err != nil {
		return nil, err
	}

	cepVO, err := createVOString(func(s string) (any, error) { return valueobjectsendereco.NewCEP(s) }, cep, "CEP")
	if err != nil {
		return nil, err
	}

	numeroVO, err := createVOString(func(s string) (any, error) { return valueobjectsendereco.NewNumero(s) }, numero, "número")
	if err != nil {
		return nil, err
	}

	complementoVO, err := createVOString(func(s string) (any, error) { return valueobjectsendereco.NewComplemento(s) }, complemento, "complemento")
	if err != nil {
		return nil, err
	}

	bairroVO, err := createVOString(func(s string) (any, error) { return valueobjectsendereco.NewBairro(s) }, bairro, "bairro")
	if err != nil {
		return nil, err
	}

	idCidadeVO, err := createVOInt(func(i int) (any, error) { return valueobjectsendereco.NewIDCidade(i) }, idCidade, "ID cidade")
	if err != nil {
		return nil, err
	}

	cidadeVO, err := createVOString(func(s string) (any, error) { return valueobjectsendereco.NewCidade(s) }, cidade, "cidade")
	if err != nil {
		return nil, err
	}

	idEstadoVO, err := createVOInt(func(i int) (any, error) { return valueobjectsendereco.NewIDEstado(i) }, idEstado, "ID estado")
	if err != nil {
		return nil, err
	}

	idRegiaoTrabalhoVO, _ := valueobjectsendereco.NewIdRegiaoTrabalho(nil)

	return &Endereco{
		ID:               valueobjects.GenerateID(),
		Rua:              ruaVO.(valueobjectsendereco.Rua),
		CEP:              cepVO.(valueobjectsendereco.CEP),
		Numero:           numeroVO.(valueobjectsendereco.Numero),
		Complemento:      complementoVO.(valueobjectsendereco.Complemento),
		Bairro:           bairroVO.(valueobjectsendereco.Bairro),
		IDCidade:         idCidadeVO.(valueobjectsendereco.IDCidade),
		Cidade:           cidadeVO.(valueobjectsendereco.Cidade),
		IDEstado:         idEstadoVO.(valueobjectsendereco.IDEstado),
		TipoEndereco:     tipoEndereco,
		IdRegiaoTrabalho: idRegiaoTrabalhoVO,
	}, nil
}

func (e *Endereco) SetIdRegiaoTrabalho(idRegiaoTrabalho int) error {
	idRegiaoTrabalhoVO, err := valueobjectsendereco.NewIdRegiaoTrabalhoFromInt(idRegiaoTrabalho)
	if err != nil {
		return err
	}
	e.IdRegiaoTrabalho = idRegiaoTrabalhoVO
	return nil
}

func (e *Endereco) GetIdRegiaoTrabalho() *int {
	return e.IdRegiaoTrabalho.Value()
}
