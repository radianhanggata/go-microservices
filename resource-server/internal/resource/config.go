package resource

import (
	"os"
)

type Config struct {
	AppPort string

	DBDSN string

	JWTPublicKeyFile string

	TLSCertFile string
	TLSKeyFile  string
}

func LoadConfig() (*Config, error) {
	cfg := &Config{
		AppPort:          getEnv("APP_PORT", "8443"),
		DBDSN:            getEnv("DB_DSN", ""),
		JWTPublicKeyFile: getEnv("JWT_PUBLIC_KEY_FILE", ""),
		TLSCertFile:      getEnv("TLS_CERT_FILE", ""),
		TLSKeyFile:       getEnv("TLS_KEY_FILE", ""),
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
