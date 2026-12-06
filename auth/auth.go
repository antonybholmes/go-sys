package auth

import (
	"crypto"
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// func LoadPrivateKey(path string) (crypto.Signer, error) {
// 	pemBytes, err := os.ReadFile(path)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// Iterate over PEM blocks (handles files containing both EC PARAMETERS and EC PRIVATE KEY)
// 	for len(pemBytes) > 0 {
// 		var block *pem.Block
// 		block, pemBytes = pem.Decode(pemBytes)
// 		if block == nil {
// 			break
// 		}

// 		switch block.Type {
// 		case "EC PRIVATE KEY":
// 			return x509.ParseECPrivateKey(block.Bytes)
// 		case "RSA PRIVATE KEY":
// 			return x509.ParsePKCS1PrivateKey(block.Bytes)
// 		case "PRIVATE KEY": // PKCS#8 format (works for both RSA and ECDSA)
// 			key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
// 			if err != nil {
// 				return nil, err
// 			}
// 			signer, ok := key.(crypto.Signer)
// 			if !ok {
// 				return nil, fmt.Errorf("parsed PKCS#8 key does not implement crypto.Signer")
// 			}
// 			return signer, nil
// 		}
// 	}
// 	return nil, fmt.Errorf("no valid private key block found in %s", path)
// }

func LoadPrivatePEM(file string) (crypto.Signer, error) {
	pemBytes, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	if strings.Contains(file, "es256") ||
		strings.Contains(file, "es384") ||
		strings.Contains(file, "es512") {
		return jwt.ParseECPrivateKeyFromPEM(pemBytes)
	}

	return jwt.ParseRSAPrivateKeyFromPEM(pemBytes)
}

func LoadPublicPEM(file string) (crypto.PublicKey, error) {
	pemBytes, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	if strings.Contains(file, "es256") ||
		strings.Contains(file, "es384") ||
		strings.Contains(file, "es512") {
		return jwt.ParseECPublicKeyFromPEM(pemBytes)
	}

	return jwt.ParseRSAPublicKeyFromPEM(pemBytes)
}

func MakeEd25519Key(key string) (ed25519.PublicKey, error) {
	publicKeyBytes, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return nil, fmt.Errorf("failed to decode public key: %v", err)
	}

	// Check the length of the decoded bytes
	if len(publicKeyBytes) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("decoded public key has invalid length: expected %d, got %d", ed25519.PublicKeySize, len(publicKeyBytes))
	}

	return ed25519.PublicKey(publicKeyBytes), nil
}
