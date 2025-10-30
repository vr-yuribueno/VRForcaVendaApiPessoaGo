package financeiro

import (
	"fmt"

	valueobjectsfinanceiro "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/financeiro/value_object"
	valueobjects "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/models/shared/value_object"
	"github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"
)

type Financeiro struct {
	ID            valueobjects.ID
	Banco         valueobjectsfinanceiro.Banco
	CodigoBanco   valueobjectsfinanceiro.CodigoBanco
	Agencia       valueobjectsfinanceiro.Agencia
	DigitoAgencia valueobjectsfinanceiro.DigitoAgencia
	ContaCorrente valueobjectsfinanceiro.ContaCorrente
	DigitoConta   valueobjectsfinanceiro.DigitoConta
	Favorecido    valueobjectsfinanceiro.Favorecido
	CPFCNPJ       valueobjectsfinanceiro.CPFCNPJ
	ClasseRisco   enums.ClasseRisco
}

func NewFinanceiro(banco string, codigoBanco int, agencia, digitoAgencia, contaCorrente, digitoConta, favorecido, cpfCnpj string, classeRisco enums.ClasseRisco) (*Financeiro, error) {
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

	bancoVO, err := createVOString(func(s string) (any, error) { return valueobjectsfinanceiro.NewBanco(s) }, banco, "banco")
	if err != nil {
		return nil, err
	}

	codigoBancoVO, err := createVOInt(func(i int) (any, error) { return valueobjectsfinanceiro.NewCodigoBanco(i) }, codigoBanco, "código banco")
	if err != nil {
		return nil, err
	}

	agenciaVO, err := createVOString(func(s string) (any, error) { return valueobjectsfinanceiro.NewAgencia(s) }, agencia, "agência")
	if err != nil {
		return nil, err
	}

	digitoAgenciaVO, err := createVOString(func(s string) (any, error) { return valueobjectsfinanceiro.NewDigitoAgencia(s) }, digitoAgencia, "dígito agência")
	if err != nil {
		return nil, err
	}

	contaCorrenteVO, err := createVOString(func(s string) (any, error) { return valueobjectsfinanceiro.NewContaCorrente(s) }, contaCorrente, "conta corrente")
	if err != nil {
		return nil, err
	}

	digitoContaVO, err := createVOString(func(s string) (any, error) { return valueobjectsfinanceiro.NewDigitoConta(s) }, digitoConta, "dígito conta")
	if err != nil {
		return nil, err
	}

	favorecidoVO, err := createVOString(func(s string) (any, error) { return valueobjectsfinanceiro.NewFavorecido(s) }, favorecido, "favorecido")
	if err != nil {
		return nil, err
	}

	cpfCnpjVO, err := createVOString(func(s string) (any, error) { return valueobjectsfinanceiro.NewCPFCNPJ(s) }, cpfCnpj, "CPF/CNPJ")
	if err != nil {
		return nil, err
	}

	return &Financeiro{
		ID:            valueobjects.GenerateID(),
		Banco:         bancoVO.(valueobjectsfinanceiro.Banco),
		CodigoBanco:   codigoBancoVO.(valueobjectsfinanceiro.CodigoBanco),
		Agencia:       agenciaVO.(valueobjectsfinanceiro.Agencia),
		DigitoAgencia: digitoAgenciaVO.(valueobjectsfinanceiro.DigitoAgencia),
		ContaCorrente: contaCorrenteVO.(valueobjectsfinanceiro.ContaCorrente),
		DigitoConta:   digitoContaVO.(valueobjectsfinanceiro.DigitoConta),
		Favorecido:    favorecidoVO.(valueobjectsfinanceiro.Favorecido),
		CPFCNPJ:       cpfCnpjVO.(valueobjectsfinanceiro.CPFCNPJ),
		ClasseRisco:   classeRisco,
	}, nil
}
