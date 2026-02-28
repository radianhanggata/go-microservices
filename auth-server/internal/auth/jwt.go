package auth

import (
	"crypto/rsa"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

var publicKey *rsa.PublicKey

func LoadKeys(cfg *Config) (*rsa.PrivateKey, error) {
	privateKeyByte, err := os.ReadFile(cfg.JWTPrivateKeyFile)
	if err != nil {
		return nil, err
	}

	publicKeyByte, err := os.ReadFile(cfg.JWTPublicKeyFile)
	if err != nil {
		return nil, err
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(privateKeyByte)
	if err != nil {
		return nil, err
	}

	publicKey, err = jwt.ParseRSAPublicKeyFromPEM(publicKeyByte)
	if err != nil {
		return nil, err
	}

	return privateKey, nil
}
