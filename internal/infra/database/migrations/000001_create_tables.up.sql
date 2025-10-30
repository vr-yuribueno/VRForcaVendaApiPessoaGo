-- financeiro
CREATE TABLE IF NOT EXISTS financeiro (
    id SERIAL PRIMARY KEY,
    banco VARCHAR,
    codigobanco INT,
    agencia VARCHAR,
    "digitoAgencia" VARCHAR,
    contacorrente VARCHAR,
    digitoconta VARCHAR,
    favorecido VARCHAR,
    cpfcnpj VARCHAR,
    "classeRisco" INT NOT NULL
);

-- migrations
CREATE TABLE IF NOT EXISTS migrations (
    id SERIAL PRIMARY KEY,
    "timestamp" BIGINT NOT NULL,
    "name" VARCHAR NOT NULL
);

-- pessoafisica
CREATE TABLE IF NOT EXISTS pessoafisica (
    id SERIAL PRIMARY KEY,
    nome VARCHAR NOT NULL,
    cpf VARCHAR NOT NULL,
    rg VARCHAR
);

-- pessoajuridica
CREATE TABLE IF NOT EXISTS pessoajuridica (
    id SERIAL PRIMARY KEY,
    razaosocial VARCHAR NOT NULL,
    nomefantasia VARCHAR NOT NULL,
    cnpj VARCHAR NOT NULL,
    regimetributario INT NOT NULL,
    inscricaoestadual VARCHAR NOT NULL
);

-- tipo_cliente
CREATE TABLE IF NOT EXISTS tipo_cliente (
    id SERIAL PRIMARY KEY,
    normal BOOLEAN NOT NULL,
    consumidor BOOLEAN NOT NULL
);

-- cliente
CREATE TABLE IF NOT EXISTS cliente (
    id SERIAL PRIMARY KEY,
    orgao_publico INT NOT NULL,
    id_tipo_cliente INT UNIQUE,
    CONSTRAINT fk_cliente_tipo_cliente FOREIGN KEY (id_tipo_cliente) REFERENCES tipo_cliente(id)
);

-- pessoa
CREATE TABLE IF NOT EXISTS pessoa (
    id SERIAL PRIMARY KEY,
    idtipocontribuinte INT NOT NULL,
    idtipopessoa INT NOT NULL,
    idpessoafisica INT UNIQUE,
    idpessoajuridica INT UNIQUE,
    idfinanceiro INT UNIQUE,
    idcliente INT UNIQUE,
    ativo BOOLEAN NOT NULL,
    lojas INT[],
    CONSTRAINT fk_cliente_pessoa FOREIGN KEY (idcliente) REFERENCES cliente(id),
    CONSTRAINT fk_financeiro_pessoa FOREIGN KEY (idfinanceiro) REFERENCES financeiro(id),
    CONSTRAINT fk_pessoafisica_pessoa FOREIGN KEY (idpessoafisica) REFERENCES pessoafisica(id),
    CONSTRAINT fk_pessoajuridica_pessoa FOREIGN KEY (idpessoajuridica) REFERENCES pessoajuridica(id)
);

-- contato
CREATE TABLE IF NOT EXISTS contato (
    id SERIAL PRIMARY KEY,
    nome VARCHAR NOT NULL,
    email VARCHAR,
    tipo_contato INT,
    telefone VARCHAR,
    celular VARCHAR,
    whatsapp BOOLEAN,
    idpessoa INT,
    CONSTRAINT fk_contato_pessoa FOREIGN KEY (idpessoa) REFERENCES pessoa(id)
);

-- endereco
CREATE TABLE IF NOT EXISTS endereco (
    id SERIAL PRIMARY KEY,
    rua VARCHAR NOT NULL,
    cep VARCHAR,
    numero VARCHAR NOT NULL,
    complemento VARCHAR,
    bairro VARCHAR NOT NULL,
    idcidade INT NOT NULL,
    cidade VARCHAR,
    idestado INT NOT NULL,
    "tipoEndereco" INT NOT NULL,
    idpessoa INT,
    "idRegiaoTrabalho" INT,
    CONSTRAINT fk_pessoa_endereco FOREIGN KEY (idpessoa) REFERENCES pessoa(id) ON DELETE CASCADE
);
