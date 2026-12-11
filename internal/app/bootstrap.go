package app

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/pocketpress/pocketpress/internal/store"
)

const installationKeysFile = "installation-keys.json"
const setupCodeLifetime = 30 * time.Minute

type installationKeys struct {
	App        string `json:"app,omitempty"`
	Encryption string `json:"encryption,omitempty"`
}

func randomSecret() (string, error) {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(secret[:]), nil
}

func readInstallationKeys(dir string) (installationKeys, error) {
	var keys installationKeys
	b, err := os.ReadFile(filepath.Join(dir, installationKeysFile))
	if err != nil {
		return keys, err
	}
	if err := json.Unmarshal(b, &keys); err != nil {
		return keys, errors.New("invalid installation-keys.json; restore the original keys")
	}
	for _, value := range []string{keys.App, keys.Encryption} {
		if value == "" {
			continue
		}
		if decoded, err := hex.DecodeString(value); err != nil || len(decoded) != 32 {
			return keys, errors.New("invalid installation-keys.json; restore the original keys")
		}
	}
	return keys, nil
}

// PrepareInstallation resolves durable credentials before the router and its
// encryption services are constructed. Explicit development keeps its local
// defaults. A bare binary uses the same bootstrap as a production container.
func (c *Config) PrepareInstallation(ctx context.Context) error {
	if !c.autoBootstrap || (c.AppSecret != "" && c.EncryptionKey != "") {
		return nil
	}
	keys, err := readInstallationKeys(c.DataDir)
	if errors.Is(err, os.ErrNotExist) {
		keys, err = c.createInstallationKeys(ctx)
	}
	if err != nil {
		return err
	}
	if c.AppSecret == "" {
		if keys.App == "" {
			return errors.New("restore the original PP_APP_SECRET for this installation")
		}
		c.AppSecret = keys.App
	}
	if c.EncryptionKey == "" {
		if keys.Encryption == "" {
			return errors.New("restore the original PP_ENCRYPTION_KEY for this installation")
		}
		c.EncryptionKey = keys.Encryption
	}
	return nil
}

// Database commands can read an existing connection without creating new secrets.
func (c *Config) loadDatabaseKey() error {
	if c.EncryptionKey != "" {
		return nil
	}
	keys, err := readInstallationKeys(c.DataDir)
	if err != nil || keys.Encryption == "" {
		return errors.New("restore PP_ENCRYPTION_KEY or the original installation-keys.json to read the saved database credential")
	}
	c.EncryptionKey = keys.Encryption
	return nil
}

func (c Config) createInstallationKeys(ctx context.Context) (installationKeys, error) {
	var keys installationKeys
	recoverKeys := errors.New("existing PocketPress data found: restore installation-keys.json or the original PP_APP_SECRET and PP_ENCRYPTION_KEY")
	for _, name := range []string{store.DBFileName, databaseSelectionFile} {
		if _, err := os.Stat(filepath.Join(c.DataDir, name)); err == nil {
			return keys, recoverKeys
		} else if !errors.Is(err, os.ErrNotExist) {
			return keys, err
		}
	}
	var err error
	if c.AppSecret == "" {
		if keys.App, err = randomSecret(); err != nil {
			return keys, err
		}
	}
	if c.EncryptionKey == "" {
		if keys.Encryption, err = randomSecret(); err != nil {
			return keys, err
		}
	}
	// Validate the full effective configuration before committing generated values.
	effective := c
	if keys.App != "" {
		effective.AppSecret = keys.App
	}
	if keys.Encryption != "" {
		effective.EncryptionKey = keys.Encryption
	}
	if err := effective.Validate(); err != nil {
		return keys, err
	}
	if err := os.MkdirAll(c.DataDir, dataDirPerm); err != nil {
		return keys, err
	}
	tmp, err := os.CreateTemp(c.DataDir, ".installation-keys-*")
	if err != nil {
		return keys, err
	}
	defer os.Remove(tmp.Name())
	if err := errors.Join(json.NewEncoder(tmp).Encode(keys), tmp.Sync(), tmp.Close()); err != nil {
		return keys, err
	}
	// Publish only complete, mode-0600 files. Concurrent starts use the winner.
	if err := os.Link(tmp.Name(), filepath.Join(c.DataDir, installationKeysFile)); err != nil {
		if errors.Is(err, os.ErrExist) {
			return readInstallationKeys(c.DataDir)
		}
		return keys, err
	}
	return keys, nil
}

func (c *Config) issueSetupCode(ctx context.Context, db *sql.DB, output io.Writer) error {
	if !c.autoBootstrap || c.SetupToken != "" {
		return nil
	}
	initialized, err := store.IsInitialized(ctx, db)
	if err != nil || initialized {
		return err
	}
	c.SetupToken, err = randomSecret()
	if err != nil {
		return err
	}
	c.setupCodeExpires = time.Now().Add(setupCodeLifetime)
	_, err = fmt.Fprintf(output, "PocketPress setup code: %s (expires in 30 minutes)\n", c.SetupToken)
	return err
}
