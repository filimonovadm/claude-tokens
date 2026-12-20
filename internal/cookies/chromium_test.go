package cookies

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"strings"
	"testing"
)

// encrypt mirrors Chromium's macOS cookie encryption.
func encrypt(t *testing.T, key []byte, hostKey, value string, schemaVersion int) []byte {
	t.Helper()
	plain := []byte(value)
	if schemaVersion >= domainHashSchemaVersion {
		h := sha256.Sum256([]byte(hostKey))
		plain = append(h[:], plain...)
	}
	pad := aes.BlockSize - len(plain)%aes.BlockSize
	plain = append(plain, bytes.Repeat([]byte{byte(pad)}, pad)...)

	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]byte, len(plain))
	cipher.NewCBCEncrypter(block, cbcIV).CryptBlocks(out, plain)
	return append([]byte(v10Prefix), out...)
}

func testKey(t *testing.T) []byte {
	t.Helper()
	key, err := DeriveKey("test-password")
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func TestDeriveKeyMatchesChromium(t *testing.T) {
	// Reference value computed independently with Python:
	//   hashlib.pbkdf2_hmac("sha1", b"peanuts", b"saltysalt", 1003, 16)
	key, err := DeriveKey("peanuts")
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0xd9, 0xa0, 0x9d, 0x49, 0x9b, 0x4e, 0x1b, 0x74, 0x61, 0xf2, 0x8e, 0x67, 0x97, 0x2c, 0x6d, 0xbd}
	if !bytes.Equal(key, want) {
		t.Fatalf("DeriveKey = %x, want %x", key, want)
	}
}

func TestDecrypt(t *testing.T) {
	key := testKey(t)
	long := strings.Repeat("sk-ant-sid01-", 10)

	tests := []struct {
		name    string
		value   string
		host    string
		version int
	}{
		{"modern schema with domain hash", long, ".claude.ai", 24},
		{"legacy schema without hash", long, ".claude.ai", 23},
		{"empty value", "", ".claude.ai", 24},
		{"value of exactly one block", "0123456789abcdef", ".claude.ai", 24},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			enc := encrypt(t, key, tt.host, tt.value, tt.version)
			got, err := Decrypt(enc, key, tt.host, tt.version)
			if err != nil {
				t.Fatalf("Decrypt: %v", err)
			}
			if got != tt.value {
				t.Fatalf("Decrypt = %q, want %q", got, tt.value)
			}
		})
	}
}

func TestDecryptErrors(t *testing.T) {
	key := testKey(t)
	valid := encrypt(t, key, ".claude.ai", "secret", 24)

	tests := []struct {
		name    string
		enc     []byte
		key     []byte
		host    string
		wantErr string
	}{
		{"wrong key", valid, bytes.Repeat([]byte{1}, 16), ".claude.ai", "wrong key"},
		{"domain hash mismatch", valid, key, ".evil.example", "domain hash mismatch"},
		{"unknown prefix", append([]byte("v11"), valid[3:]...), key, ".claude.ai", "unsupported"},
		{"truncated ciphertext", valid[:len(valid)-1], key, ".claude.ai", "multiple"},
		{"prefix only", []byte(v10Prefix), key, ".claude.ai", "multiple"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Decrypt(tt.enc, tt.key, tt.host, 24)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Decrypt error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestUnpadPKCS7(t *testing.T) {
	tests := []struct {
		in   []byte
		want []byte
		ok   bool
	}{
		{[]byte("abc\x03\x03\x03"), []byte("abc"), true},
		{bytes.Repeat([]byte{16}, 16), []byte{}, true},
		{[]byte("abc\x00"), nil, false},
		{[]byte("abc\x02\x03"), nil, false},
		{[]byte("abc\x11"), nil, false},
		{nil, nil, false},
	}
	for _, tt := range tests {
		got, err := unpadPKCS7(tt.in)
		if (err == nil) != tt.ok || (tt.ok && !bytes.Equal(got, tt.want)) {
			t.Errorf("unpadPKCS7(%q) = %q, %v", tt.in, got, err)
		}
	}
}
