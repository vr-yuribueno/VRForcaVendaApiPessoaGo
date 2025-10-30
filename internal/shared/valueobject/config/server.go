package config

type ServerConfig struct {
	host            Host
	port            Port
	readTimeout     Duration
	writeTimeout    Duration
	idleTimeout     Duration
	shutdownTimeout Duration
}

func NewServerConfig(
	host Host,
	port Port,
	readTimeout Duration,
	writeTimeout Duration,
	idleTimeout Duration,
	shutdownTimeout Duration,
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

func (sc *ServerConfig) Host() Host {
	return sc.host
}

func (sc *ServerConfig) Port() Port {
	return sc.port
}

func (sc *ServerConfig) ReadTimeout() Duration {
	return sc.readTimeout
}

func (sc *ServerConfig) WriteTimeout() Duration {
	return sc.writeTimeout
}

func (sc *ServerConfig) IdleTimeout() Duration {
	return sc.idleTimeout
}

func (sc *ServerConfig) ShutdownTimeout() Duration {
	return sc.shutdownTimeout
}

func (sc *ServerConfig) Address() string {
	return sc.host.String() + ":" + sc.port.String()
}
