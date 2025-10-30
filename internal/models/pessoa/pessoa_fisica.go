package pessoa

import (
	valueobjectspessoa "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/pessoa/value_object"
	valueobjects "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/shared/value_object"
)

type PessoaFisica struct {
	ID   valueobjects.ID
	Nome valueobjects.Nome
	CPF  valueobjectspessoa.CPF
	RG   valueobjectspessoa.RG
}

func NewPessoaFisica(nome, cpf, rg string) (*PessoaFisica, error) {
	createVO := func(createFunc func(string) (any, error), value string, _ string) (any, error) {
		result, err := createFunc(value)
		if err != nil {
			return nil, err
		}
		return result, nil
	}

	nomeVO, err := createVO(func(s string) (any, error) { return valueobjects.NewNome(s) }, nome, "nome")
	if err != nil {
		return nil, err
	}

	cpfVO, err := createVO(func(s string) (any, error) { return valueobjectspessoa.NewCPF(s) }, cpf, "CPF")
	if err != nil {
		return nil, err
	}

	rgVO, err := createVO(func(s string) (any, error) { return valueobjectspessoa.NewRG(s) }, rg, "RG")
	if err != nil {
		return nil, err
	}

	return &PessoaFisica{
		ID:   valueobjects.GenerateID(),
		Nome: nomeVO.(valueobjects.Nome),
		CPF:  cpfVO.(valueobjectspessoa.CPF),
		RG:   rgVO.(valueobjectspessoa.RG),
	}, nil
}
