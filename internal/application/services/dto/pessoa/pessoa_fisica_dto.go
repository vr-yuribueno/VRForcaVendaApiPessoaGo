package dto

type PessoaFisicaRequest struct {
	Nome string `json:"nome" validate:"required"`
	CPF  string `json:"cpf" validate:"required"`
	RG   string `json:"rg" validate:"required"`
}

type PessoaFisicaResponse struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
	CPF  string `json:"cpf"`
	RG   string `json:"rg"`
}
