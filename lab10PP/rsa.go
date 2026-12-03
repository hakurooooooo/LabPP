package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"path/filepath"
)

func rsaKeys(dir string) error {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}
	if err = writePrivate(filepath.Join(dir, "decrypt.pem"), key); err != nil {
		return err
	}
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return err
	}
	return writePEM(filepath.Join(dir, "encrypt.pem"), "PUBLIC KEY", der, 0644)
}
func rsaText(path, text string, decrypt bool) (string, error) {
	der, err := keyDER(path)
	if err != nil {
		return "", err
	}
	if decrypt {
		parsed, err := x509.ParsePKCS8PrivateKey(der)
		if err != nil {
			return "", err
		}
		key, ok := parsed.(*rsa.PrivateKey)
		if !ok {
			return "", errors.New("expected RSA private key")
		}
		data, err := base64.StdEncoding.DecodeString(text)
		if err != nil {
			return "", err
		}
		plain, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, key, data, nil)
		return string(plain), err
	}
	parsed, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return "", err
	}
	key, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return "", errors.New("expected RSA public key")
	}
	data, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, key, []byte(text), nil)
	return base64.StdEncoding.EncodeToString(data), err
}
