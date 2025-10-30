package dto

import "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/pkg/enums"

type FinanceiroRequest struct {
	Banco         string            `json:"banco" validate:"required"`
	CodigoBanco   int               `json:"codigo_banco" validate:"required"`
	Agencia       string            `json:"agencia" validate:"required"`
	DigitoAgencia string            `json:"digito_agencia" validate:"required"`
	ContaCorrente string            `json:"conta_corrente" validate:"required"`
	DigitoConta   string            `json:"digito_conta" validate:"required"`
	Favorecido    string            `json:"favorecido" validate:"required"`
	CPFCNPJ       string            `json:"cpf_cnpj" validate:"required"`
	ClasseRisco   enums.ClasseRisco `json:"classe_risco" validate:"required"`
}

type FinanceiroResponse struct {
	ID            string            `json:"id"`
	Banco         string            `json:"banco"`
	CodigoBanco   int               `json:"codigo_banco"`
	Agencia       string            `json:"agencia"`
	DigitoAgencia string            `json:"digito_agencia"`
	ContaCorrente string            `json:"conta_corrente"`
	DigitoConta   string            `json:"digito_conta"`
	Favorecido    string            `json:"favorecido"`
	CPFCNPJ       string            `json:"cpf_cnpj"`
	ClasseRisco   enums.ClasseRisco `json:"classe_risco"`
}
