package cookies

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	_ "modernc.org/sqlite" // pure-Go SQLite driver
)

// Store describes where an Electron app keeps its cookies.
type Store struct {
	// DBPath is the Chromium "Cookies" SQLite database.
	DBPath string
	// KeychainService is the Keychain item holding the encryption password.
	KeychainService string
}

// ClaudeDesktop returns the cookie store of the Claude Desktop app.
func ClaudeDesktop() (Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Store{}, err
	}
	return Store{
		DBPath:          filepath.Join(home, "Library", "Application Support", "Claude", "Cookies"),
		KeychainService: "Claude Safe Storage",
	}, nil
}

// Read returns the decrypted values of the named cookies set for domain
// (and its subdomains). Cookies that are absent are omitted from the result.
func (s Store) Read(ctx context.Context, domain string, names ...string) (map[string]string, error) {
	password, err := keychainPassword(ctx, s.KeychainService)
	if err != nil {
		return nil, err
	}
	key, err := DeriveKey(password)
	if err != nil {
		return nil, err
	}

	// The live database is locked by the running app, so work on a snapshot.
	dir, err := os.MkdirTemp("", "claude-tokens-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	snapshot, err := snapshotDB(s.DBPath, dir)
	if err != nil {
		return nil, fmt.Errorf("copy cookie database: %w", err)
	}

	db, err := sql.Open("sqlite", snapshot)
	if err != nil {
		return nil, fmt.Errorf("open cookie database: %w", err)
	}
	defer db.Close()

	version, err := schemaVersion(ctx, db)
	if err != nil {
		return nil, err
	}

	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(names)), ",")
	args := []any{domain, "%." + domain}
	for _, n := range names {
		args = append(args, n)
	}
	rows, err := db.QueryContext(ctx,
		`SELECT host_key, name, value, encrypted_value FROM cookies
		 WHERE (host_key = ? OR host_key LIKE ?) AND name IN (`+placeholders+`)`,
		args...)
	if err != nil {
		return nil, fmt.Errorf("query cookies: %w", err)
	}
	defer rows.Close()

	result := make(map[string]string, len(names))
	var decryptErrs []error
	for rows.Next() {
		var host, name, plain string
		var enc []byte
		if err := rows.Scan(&host, &name, &plain, &enc); err != nil {
			return nil, err
		}
		if len(enc) == 0 {
			result[name] = plain
			continue
		}
		val, err := Decrypt(enc, key, host, version)
		if err != nil {
			decryptErrs = append(decryptErrs, fmt.Errorf("cookie %s: %w", name, err))
			continue
		}
		result[name] = val
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(result) == 0 && len(decryptErrs) > 0 {
		return nil, errors.Join(decryptErrs...)
	}
	return result, nil
}

func keychainPassword(ctx context.Context, service string) (string, error) {
	out, err := exec.CommandContext(ctx, "security", "find-generic-password", "-s", service, "-w").Output()
	if err != nil {
		return "", fmt.Errorf("read %q from Keychain (is the app installed and signed in?): %w", service, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func schemaVersion(ctx context.Context, db *sql.DB) (int, error) {
	var v string
	if err := db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = 'version'`).Scan(&v); err != nil {
		return 0, fmt.Errorf("read cookie database version: %w", err)
	}
	return strconv.Atoi(v)
}

// snapshotDB copies the database together with its rollback journal or WAL,
// so SQLite can recover a consistent state from the copy.
func snapshotDB(src, dir string) (string, error) {
	dst := filepath.Join(dir, filepath.Base(src))
	if err := copyFile(src, dst); err != nil {
		return "", err
	}
	for _, suffix := range []string{"-journal", "-wal"} {
		err := copyFile(src+suffix, dst+suffix)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	return dst, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
