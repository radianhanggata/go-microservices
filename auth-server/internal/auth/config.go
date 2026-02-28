package auth

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	AppPort string

	DBDSN string

	JWTPrivateKeyFile string
	JWTPublicKeyFile  string
	JWTExpire         time.Duration

	TLSCertFile string
	TLSKeyFile  string
}

func LoadConfig() (*Config, error) {
	expMinutes, err := strconv.Atoi(getEnv("JWT_EXPIRE_MINUTES", "15"))
	if err != nil {
		return nil, fmt.Errorf("Invalid JWT_EXPIRE_MINUTES")
	}

	cfg := &Config{
		AppPort:           getEnv("APP_PORT", "8443"),
		DBDSN:             getEnv("DB_DSN", ""),
		JWTPrivateKeyFile: getEnv("JWT_PRIVATE_KEY_FILE", ""),
		JWTPublicKeyFile:  getEnv("JWT_PUBLIC_KEY_FILE", ""),
		JWTExpire:         time.Duration(expMinutes) * time.Minute,
		TLSCertFile:       getEnv("TLS_CERT_FILE", ""),
		TLSKeyFile:        getEnv("TLS_KEY_FILE", ""),
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
