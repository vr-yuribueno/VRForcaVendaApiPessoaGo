package config

import (
	valueobjects "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/shared/valueobject/config"
	valueobjectsdatabase "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/shared/valueobject/config/database"
)

type DatabaseConfig struct {
	host         valueobjects.Host
	port         valueobjects.Port
	user         valueobjectsdatabase.DatabaseUser
	password     valueobjectsdatabase.DatabasePassword
	sslMode      valueobjectsdatabase.SSLMode
	databaseName valueobjectsdatabase.DatabaseName
}

func NewDatabaseConfig(
	host valueobjects.Host,
	port valueobjects.Port,
	user valueobjectsdatabase.DatabaseUser,
	password valueobjectsdatabase.DatabasePassword,
	sslMode valueobjectsdatabase.SSLMode,
	databaseName valueobjectsdatabase.DatabaseName,

) *DatabaseConfig {
	return &DatabaseConfig{
		host:         host,
		port:         port,
		user:         user,
		password:     password,
		sslMode:      sslMode,
		databaseName: databaseName,
	}

}
func (d *DatabaseConfig) Host() valueobjects.Host {
	return d.host
}

func (d *DatabaseConfig) Port() valueobjects.Port {
	return d.port
}

func (d *DatabaseConfig) User() valueobjectsdatabase.DatabaseUser {
	return d.user
}

func (d *DatabaseConfig) Password() valueobjectsdatabase.DatabasePassword {
	return d.password
}

func (d *DatabaseConfig) SSLMode() valueobjectsdatabase.SSLMode {
	return d.sslMode
}

func (d *DatabaseConfig) DatabaseName() valueobjectsdatabase.DatabaseName {
	return d.databaseName
}
