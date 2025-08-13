package infra

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"

	"github.com/Vovarama1992/go-goblin/internal/wallet/ports"
)

type CryptoImpl struct{}

func NewCrypto() *CryptoImpl { return &CryptoImpl{} }

type encBlob struct {
	Key                 string `json:"key"`
	IV                  string `json:"iv"`
	EncryptedPrivateKey string `json:"encryptedPrivateKey"`
}

func (c *CryptoImpl) EncryptPrivateKey(plain string) (string, error) {
	key := make([]byte, 32) // AES-256
	iv := make([]byte, 16)  // CBC IV
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return "", err
	}
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	padded := pkcs7Pad([]byte(plain), aes.BlockSize)
	cbc := cipher.NewCBCEncrypter(block, iv)
	ct := make([]byte, len(padded))
	cbc.CryptBlocks(ct, padded)

	out, _ := json.Marshal(encBlob{
		Key:                 hex.EncodeToString(key),
		IV:                  hex.EncodeToString(iv),
		EncryptedPrivateKey: hex.EncodeToString(ct),
	})
	return string(out), nil
}

func (c *CryptoImpl) DecryptPrivateKey(encrypted string) (string, error) {
	var blob encBlob
	if err := json.Unmarshal([]byte(encrypted), &blob); err != nil {
		return "", err
	}
	key, err := hex.DecodeString(blob.Key)
	if err != nil {
		return "", err
	}
	iv, err := hex.DecodeString(blob.IV)
	if err != nil {
		return "", err
	}
	ct, err := hex.DecodeString(blob.EncryptedPrivateKey)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	if len(ct)%aes.BlockSize != 0 {
		return "", errors.New("invalid ciphertext length")
	}
	cbc := cipher.NewCBCDecrypter(block, iv)
	pt := make([]byte, len(ct))
	cbc.CryptBlocks(pt, ct)
	pt, err = pkcs7Unpad(pt, aes.BlockSize)
	if err != nil {
		return "", err
	}
	return string(pt), nil
}

func pkcs7Pad(b []byte, blockSize int) []byte {
	pad := blockSize - (len(b) % blockSize)
	out := make([]byte, len(b)+pad)
	copy(out, b)
	for i := len(b); i < len(out); i++ {
		out[i] = byte(pad)
	}
	return out
}

func pkcs7Unpad(b []byte, blockSize int) ([]byte, error) {
	if len(b) == 0 || len(b)%blockSize != 0 {
		return nil, errors.New("invalid padding")
	}
	pad := int(b[len(b)-1])
	if pad == 0 || pad > blockSize || pad > len(b) {
		return nil, errors.New("invalid padding")
	}
	for i := 0; i < pad; i++ {
		if b[len(b)-1-i] != byte(pad) {
			return nil, errors.New("invalid padding")
		}
	}
	return b[:len(b)-pad], nil
}

var _ ports.Crypto = (*CryptoImpl)(nil)
