package jwt

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
)

// Globals — these hold your loaded keys
var (
	PrivateKey *rsa.PrivateKey
	PublicKey  *rsa.PublicKey
)

// Load RSA private and public keys from PEM files
func LoadKeys(privatePath, publicPath string) error {
	privateBytes, err := os.ReadFile(privatePath)
	if err != nil {
		return fmt.Errorf("error reading private key: %w", err)
	}

	block, _ := pem.Decode(privateBytes)
	if block == nil || block.Type != "PRIVATE KEY" {
		return fmt.Errorf("failed to decode PEM block containing private key")
	}

	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("error parsing private key: %w", err)
	}
	var ok bool
	PrivateKey, ok = privateKey.(*rsa.PrivateKey)
	if !ok {
		return fmt.Errorf("not an RSA private key")
	}

	publicBytes, err := os.ReadFile(publicPath)
	if err != nil {
		return fmt.Errorf("error reading public key: %w", err)
	}

	block, _ = pem.Decode(publicBytes)
	if block == nil || block.Type != "PUBLIC KEY" {
		return fmt.Errorf("failed to decode PEM block containing public key")
	}

	pubKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("error parsing public key: %w", err)
	}

	PublicKey, ok = pubKey.(*rsa.PublicKey)
	if !ok {
		return fmt.Errorf("not an RSA public key")
	}

	return nil
}
