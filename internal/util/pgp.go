package util

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"

	"golang.org/x/crypto/openpgp"
)

type PGPManager struct {
	publicKey  []byte
	privateKey []byte
}

func NewPGPManager(publicKey, privateKey string) *PGPManager {
	return &PGPManager{
		publicKey:  []byte(publicKey),
		privateKey: []byte(privateKey),
	}
}

// Encrypt шифрует данные с помощью публичного ключа
func (manager *PGPManager) Encrypt(plaintext string) (string, error) {
	entityList, err := openpgp.ReadArmoredKeyRing(bytes.NewReader(manager.publicKey))
	if err != nil {
		return "", errors.New("failed to read public key: " + err.Error())
	}

	buf := new(bytes.Buffer)
	w, err := openpgp.Encrypt(buf, entityList, nil, nil, nil)
	if err != nil {
		return "", errors.New("failed to create encryptor: " + err.Error())
	}

	_, err = w.Write([]byte(plaintext))
	if err != nil {
		return "", errors.New("failed to write plaintext: " + err.Error())
	}

	err = w.Close()
	if err != nil {
		return "", errors.New("failed to close encryptor: " + err.Error())
	}

	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// Decrypt расшифровывает данные с помощью приватного ключа
func (manager *PGPManager) Decrypt(ciphertext string) (string, error) {
	ciphertextBytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", errors.New("failed to decode base64: " + err.Error())
	}

	entityList, err := openpgp.ReadArmoredKeyRing(bytes.NewReader(manager.privateKey))
	if err != nil {
		return "", errors.New("failed to read private key: " + err.Error())
	}

	var entity *openpgp.Entity
	for _, e := range entityList {
		if e.PrivateKey != nil {
			entity = e
			break
		}
	}

	if entity == nil {
		return "", errors.New("no private key found")
	}

	md, err := openpgp.ReadMessage(bytes.NewReader(ciphertextBytes), entityList, nil, nil)
	if err != nil {
		return "", errors.New("failed to decrypt: " + err.Error())
	}

	plaintext, err := io.ReadAll(md.UnverifiedBody)
	if err != nil {
		return "", errors.New("failed to read plaintext: " + err.Error())
	}

	return string(plaintext), nil
}
