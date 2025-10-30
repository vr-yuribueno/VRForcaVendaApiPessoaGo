package config

import (
	"os"

	valueobjects "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/shared/valueobject/config"
	valueobjectsdatabase "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/shared/valueobject/config/database"
)

func LoadServerConfig() (*ServerConfig, error) {
	host, err := valueobjects.NewHost(getEnvWithDefault("SERVER_HOST", "localhost"))
	if err != nil {
		return nil, err
	}

	port, err := valueobjects.NewPortFromString(getEnvWithDefault("SERVER_PORT", "8080"))
	if err != nil {
		return nil, err
	}

	readTimeout, err := valueobjects.NewDurationFromString(getEnvWithDefault("SERVER_READ_TIMEOUT", "30s"))
	if err != nil {
		return nil, err
	}

	writeTimeout, err := valueobjects.NewDurationFromString(getEnvWithDefault("SERVER_WRITE_TIMEOUT", "30s"))
	if err != nil {
		return nil, err
	}

	idleTimeout, err := valueobjects.NewDurationFromString(getEnvWithDefault("SERVER_IDLE_TIMEOUT", "60s"))
	if err != nil {
		return nil, err
	}

	shutdownTimeout, err := valueobjects.NewDurationFromString(getEnvWithDefault("SERVER_SHUTDOWN_TIMEOUT", "10s"))
	if err != nil {
		return nil, err
	}

	return NewServerConfig(host, port, readTimeout, writeTimeout, idleTimeout, shutdownTimeout), nil
}

func LoadDatabaseConfig() (*DatabaseConfig, error) {
	host, err := valueobjects.NewHost(getEnvWithDefault("DB_HOST", "localhost"))
	if err != nil {
		return nil, err
	}

	port, err := valueobjects.NewPortFromString(getEnvWithDefault("DB_PORT", "5432"))
	if err != nil {
		return nil, err
	}

	user, err := valueobjectsdatabase.NewDatabaseUser(getEnvWithDefault("DB_USER", "postgres"))
	if err != nil {
		return nil, err
	}

	password, err := valueobjectsdatabase.NewDatabasePassword(getEnvWithDefault("DB_PASSWORD", "postgres"))
	if err != nil {
		return nil, err
	}

	sslMode, err := valueobjectsdatabase.NewSSLMode(getEnvWithDefault("DB_SSL_MODE", "disable"))
	if err != nil {
		return nil, err
	}

	databaseName, err := valueobjectsdatabase.NewDatabaseName(getEnvWithDefault("DB_NAME", "vrforcavenda"))
	if err != nil {
		return nil, err
		
	}

	return NewDatabaseConfig(host, port, user, password, sslMode, databaseName), nil
}

func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
