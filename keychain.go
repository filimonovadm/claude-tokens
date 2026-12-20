package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha1"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"strings"

	_ "modernc.org/sqlite"

	"golang.org/x/crypto/pbkdf2"
)

// ReadClaudeDesktopCookies reads sessionKey and sessionKeyLC from the Claude
// Desktop Electron app's encrypted SQLite cookie store on macOS.
// Requires Claude Desktop to be installed and logged in.
func ReadClaudeDesktopCookies() (sessionKey, sessionKeyLC string, err error) {
	// Get decryption key from macOS Keychain.
	// Electron stores the AES password in the Keychain as "Claude Safe Storage".
	out, err := exec.Command("security", "find-generic-password", "-s", "Claude Safe Storage", "-w").Output()
	if err != nil {
		return "", "", fmt.Errorf("keychain read failed (is Claude Desktop installed and logged in?): %w", err)
	}
	keychainPass := strings.TrimSpace(string(out))

	// Chromium AES key derivation: PBKDF2-SHA1(password, salt="saltysalt", 1003 iterations, 16 bytes)
	aesKey := pbkdf2.Key([]byte(keychainPass), []byte("saltysalt"), 1003, 16, sha1.New)

	// Copy DB to avoid "database is locked" on live SQLite file
	dbPath := os.ExpandEnv("${HOME}/Library/Application Support/Claude/Cookies")
	tmpPath := os.ExpandEnv("${HOME}/Library/Application Support/Claude/Cookies.claudetokens.tmp")
	if copyErr := copyFile(dbPath, tmpPath); copyErr != nil {
		return "", "", fmt.Errorf("cannot read Claude Desktop cookies: %w", copyErr)
	}
	defer os.Remove(tmpPath)

	db, err := sql.Open("sqlite", tmpPath+"?mode=ro")
	if err != nil {
		return "", "", fmt.Errorf("open cookie db: %w", err)
	}
	defer db.Close()

	rows, err := db.Query(`SELECT name, encrypted_value FROM cookies WHERE name IN ('sessionKey', 'sessionKeyLC')`)
	if err != nil {
		return "", "", fmt.Errorf("query cookies: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		var enc []byte
		if err := rows.Scan(&name, &enc); err != nil {
			continue
		}
		val, err := decryptChromiumCookie(enc, aesKey)
		if err != nil {
			continue
		}
		switch name {
		case "sessionKey":
			sessionKey = val
		case "sessionKeyLC":
			sessionKeyLC = val
		}
	}

	if sessionKey == "" {
		return "", "", fmt.Errorf("sessionKey not found in Claude Desktop cookies — make sure Claude Desktop is running and logged in")
	}
	return sessionKey, sessionKeyLC, nil
}

// decryptChromiumCookie decrypts a Chromium v10 AES-128-CBC cookie on macOS.
//
// Format: "v10" prefix (3 bytes) + 16-byte per-cookie IV + AES-CBC ciphertext.
// After decryption, the first 16 bytes are a Chromium-internal prefix that is
// discarded; the actual cookie value follows.
func decryptChromiumCookie(enc []byte, key []byte) (string, error) {
	if len(enc) < 20 || string(enc[:3]) != "v10" {
		// Unencrypted or old format — return as-is
		return strings.TrimSpace(string(enc)), nil
	}
	iv := enc[3:19]
	ciphertext := enc[19:]

	if len(ciphertext)%aes.BlockSize != 0 {
		return "", fmt.Errorf("ciphertext not block-aligned")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	plaintext := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plaintext, ciphertext)

	// Skip the 16-byte Chromium internal prefix
	if len(plaintext) < 16 {
		return "", fmt.Errorf("plaintext too short after decryption")
	}
	actual := plaintext[16:]

	// Remove PKCS7 padding
	if len(actual) > 0 && int(actual[len(actual)-1]) <= aes.BlockSize {
		padLen := int(actual[len(actual)-1])
		if padLen <= len(actual) {
			actual = actual[:len(actual)-padLen]
		}
	}

	return strings.TrimRight(string(actual), "\x00"), nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0600)
}
