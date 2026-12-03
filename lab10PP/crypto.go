package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"strings"
)

func digest(algorithm, text string) ([]byte, error) {
	var h hash.Hash
	switch strings.ToLower(algorithm) {
	case "md5":
		h = md5.New()
	case "", "sha256", "sha-256":
		h = sha256.New()
	case "sha512", "sha-512":
		h = sha512.New()
	default:
		return nil, errors.New("choose md5, sha256 or sha512")
	}
	h.Write([]byte(text))
	return h.Sum(nil), nil
}
func checkHash(alg, text, expected string) (bool, error) {
	sum, err := digest(alg, text)
	if err != nil {
		return false, err
	}
	value, err := hex.DecodeString(strings.TrimSpace(expected))
	if err != nil || len(value) != len(sum) {
		return false, errors.New("invalid hex digest or digest length")
	}
	return subtle.ConstantTimeCompare(sum, value) == 1, nil
}
func aesText(key, text string, decrypt bool) (string, error) {
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", errors.New("AES key must be 16, 24 or 32 bytes")
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if decrypt {
		data, err := base64.StdEncoding.DecodeString(text)
		if err != nil || len(data) < gcm.NonceSize()+gcm.Overhead() {
			return "", errors.New("invalid encrypted data")
		}
		plain, err := gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], nil)
		if err != nil {
			return "", errors.New("wrong key or modified data")
		}
		return string(plain), nil
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(text), nil)), nil
}

// Publish a complete set together. Existing key directories are preserved.
func newKeyDir(path string, generate func(string) error) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists", path)
	} else if !os.IsNotExist(err) {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(path), ".lab10-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err = generate(tmp); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
func writePEM(path, kind string, der []byte, mode os.FileMode) error {
	return os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}), mode)
}
func writePrivate(path string, key any) error {
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	return writePEM(path, "PRIVATE KEY", der, 0600)
}
func signingKeys(path string) error {
	return newKeyDir(path, func(dir string) error {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		if err = writePrivate(filepath.Join(dir, "private.pem"), priv); err != nil {
			return err
		}
		der, err := x509.MarshalPKIXPublicKey(pub)
		if err != nil {
			return err
		}
		if err = writePEM(filepath.Join(dir, "public.pem"), "PUBLIC KEY", der, 0644); err != nil {
			return err
		}
		return rsaKeys(dir)
	})
}
func keyDER(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	b, _ := pem.Decode(data)
	if b == nil {
		return nil, errors.New("invalid PEM key")
	}
	return b.Bytes, nil
}

type envelope struct {
	Message   string `json:"message"`
	Signature []byte `json:"signature"`
}

func sign(path, text string) ([]byte, error) {
	der, err := keyDER(path)
	if err != nil {
		return nil, err
	}
	key, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, err
	}
	priv, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("expected Ed25519 private key")
	}
	return json.MarshalIndent(envelope{text, ed25519.Sign(priv, []byte(text))}, "", "  ")
}
func verify(path string, data []byte) (string, error) {
	der, err := keyDER(path)
	if err != nil {
		return "", err
	}
	key, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return "", err
	}
	pub, ok := key.(ed25519.PublicKey)
	if !ok {
		return "", errors.New("expected Ed25519 public key")
	}
	var e envelope
	if err = json.Unmarshal(data, &e); err != nil {
		return "", err
	}
	if !ed25519.Verify(pub, []byte(e.Message), e.Signature) {
		return "", errors.New("invalid signature")
	}
	return e.Message, nil
}
