package util

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

type HMACManager struct {
	secret []byte
}

func NewHMACManager(secret string) *HMACManager {
	return &HMACManager{
		secret: []byte(secret),
	}
}

// Generate вычисляет HMAC для переданных данных
func (manager *HMACManager) Generate(data string) string {
	hash := hmac.New(sha256.New, manager.secret)
	hash.Write([]byte(data))
	return hex.EncodeToString(hash.Sum(nil))
}

// Verify проверяет целостность данных, сравнивая переданную подпись с вычисленной
func (manager *HMACManager) Verify(data, expectedHMAC string) bool {
	computed := manager.Generate(data)
	return hmac.Equal([]byte(computed), []byte(expectedHMAC))
}
