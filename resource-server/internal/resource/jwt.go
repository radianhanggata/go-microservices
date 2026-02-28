package resource

import (
	"crypto/rsa"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

func LoadKeys(cfg *Config) (*rsa.PublicKey, error) {
	publicKeyByte, err := os.ReadFile(cfg.JWTPublicKeyFile)
	if err != nil {
		return nil, err
	}

	publicKey, err := jwt.ParseRSAPublicKeyFromPEM(publicKeyByte)
	if err != nil {
		return nil, err
	}

	return publicKey, nil
}
