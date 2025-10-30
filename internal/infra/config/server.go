package config

import (
	"fmt"
	valueobjects "github.com/vr-yuribueno/VRForcaVendaApiPessoaGo/internal/shared/valueobject/config"
)

type ServerConfig struct {
	host            valueobjects.Host
	port            valueobjects.Port
	readTimeout     valueobjects.Duration
	writeTimeout    valueobjects.Duration
	idleTimeout     valueobjects.Duration
	shutdownTimeout valueobjects.Duration
}

func NewServerConfig(
	host valueobjects.Host,
	port valueobjects.Port,
	readTimeout valueobjects.Duration,
	writeTimeout valueobjects.Duration,
	idleTimeout valueobjects.Duration,
	shutdownTimeout valueobjects.Duration,
) *ServerConfig {
	return &ServerConfig{
		host:            host,
		port:            port,
		readTimeout:     readTimeout,
		writeTimeout:    writeTimeout,
		idleTimeout:     idleTimeout,
		shutdownTimeout: shutdownTimeout,
	}
}

func (s *ServerConfig) Host() valueobjects.Host {
	return s.host
}

func (s *ServerConfig) Port() valueobjects.Port {
	return s.port
}

func (s *ServerConfig) ReadTimeout() valueobjects.Duration {
	return s.readTimeout
}

func (s *ServerConfig) WriteTimeout() valueobjects.Duration {
	return s.writeTimeout
}

func (s *ServerConfig) IdleTimeout() valueobjects.Duration {
	return s.idleTimeout
}

func (s *ServerConfig) ShutdownTimeout() valueobjects.Duration {
	return s.shutdownTimeout
}

func (s *ServerConfig) Address() string {
	return fmt.Sprintf("%s:%s", s.host.String(), s.port.String())
}
