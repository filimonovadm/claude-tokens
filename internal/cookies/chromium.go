// Package cookies reads cookies from the encrypted cookie store of a
// Chromium-based (Electron) application on macOS.
package cookies

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/sha1"
	"crypto/sha256"
	"errors"
	"fmt"
)

// Chromium's macOS cookie encryption parameters (os_crypt_mac.mm).
const (
	v10Prefix        = "v10"
	pbkdf2Salt       = "saltysalt"
	pbkdf2Iterations = 1003
	aesKeyLen        = 16

	// Starting with cookie DB schema version 24, Chromium prepends
	// SHA-256(host_key) to the plaintext before encrypting it.
	domainHashSchemaVersion = 24
	domainHashLen           = sha256.Size
)

// cbcIV is the fixed IV Chromium uses on macOS: 16 space characters.
var cbcIV = bytes.Repeat([]byte{' '}, aes.BlockSize)

// DeriveKey turns the "<App> Safe Storage" Keychain password into the
// AES-128 key used for cookie encryption.
func DeriveKey(password string) ([]byte, error) {
	return pbkdf2.Key(sha1.New, password, []byte(pbkdf2Salt), pbkdf2Iterations, aesKeyLen)
}

// Decrypt decrypts a single "v10" cookie value.
//
// Layout: "v10" || AES-128-CBC(key, IV = 16 spaces, PKCS#7(plaintext)).
// For schemaVersion >= 24 the plaintext is SHA-256(hostKey) || value; the
// hash is verified when hostKey is non-empty and then stripped.
func Decrypt(enc, key []byte, hostKey string, schemaVersion int) (string, error) {
	if !bytes.HasPrefix(enc, []byte(v10Prefix)) {
		return "", fmt.Errorf("unsupported cookie encryption format")
	}
	ciphertext := enc[len(v10Prefix):]
	if len(ciphertext) == 0 || len(ciphertext)%aes.BlockSize != 0 {
		return "", fmt.Errorf("ciphertext length %d is not a positive multiple of %d", len(ciphertext), aes.BlockSize)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	plaintext := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, cbcIV).CryptBlocks(plaintext, ciphertext)

	plaintext, err = unpadPKCS7(plaintext)
	if err != nil {
		return "", fmt.Errorf("wrong key or corrupted value: %w", err)
	}

	if schemaVersion >= domainHashSchemaVersion {
		if len(plaintext) < domainHashLen {
			return "", fmt.Errorf("plaintext shorter than domain hash")
		}
		if hostKey != "" {
			want := sha256.Sum256([]byte(hostKey))
			if !bytes.Equal(plaintext[:domainHashLen], want[:]) {
				return "", fmt.Errorf("domain hash mismatch for %q", hostKey)
			}
		}
		plaintext = plaintext[domainHashLen:]
	}
	return string(plaintext), nil
}

var errBadPadding = errors.New("invalid PKCS#7 padding")

func unpadPKCS7(b []byte) ([]byte, error) {
	if len(b) == 0 {
		return nil, errBadPadding
	}
	n := int(b[len(b)-1])
	if n == 0 || n > aes.BlockSize || n > len(b) {
		return nil, errBadPadding
	}
	for _, c := range b[len(b)-n:] {
		if int(c) != n {
			return nil, errBadPadding
		}
	}
	return b[:len(b)-n], nil
}
