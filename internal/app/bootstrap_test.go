package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pocketpress/pocketpress/internal/store"
)

func TestBootstrapKeepsIndependentKeysAcrossDomains(t *testing.T) {
	env := map[string]string{"PP_DATA_DIR": t.TempDir()}
	first := LoadConfig(fakeEnv(env))
	if err := first.PrepareInstallation(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(first.AppSecret) != 64 || len(first.EncryptionKey) != 64 || first.EncryptionKey == first.AppSecret {
		t.Fatal("expected independent 256-bit secrets")
	}
	path := filepath.Join(first.DataDir, installationKeysFile)
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("expected a private installation key file")
	}
	env["PP_PUBLIC_URL"] = "https://new.example"
	env["PP_ENV"] = "production"
	next := LoadConfig(fakeEnv(env))
	if err := next.PrepareInstallation(t.Context()); err != nil || next.EncryptionKey != first.EncryptionKey || next.AppSecret != first.AppSecret {
		t.Fatal("changing the public URL must preserve both keys", err)
	}
	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	restart := LoadConfig(fakeEnv(env))
	if restart.PrepareInstallation(t.Context()) == nil {
		t.Fatal("damaged key file accepted")
	}
}

func TestBootstrapExplicitSecretsAndRecovery(t *testing.T) {
	dir := t.TempDir()
	explicit := strings.Repeat("x", 40)
	env := map[string]string{"PP_ENV": "production", "PP_DATA_DIR": dir, "PP_APP_SECRET": explicit}
	cfg := LoadConfig(fakeEnv(env))
	if err := cfg.PrepareInstallation(t.Context()); err != nil || cfg.AppSecret != explicit {
		t.Fatal("explicit application secret should win", err)
	}
	keys, err := readInstallationKeys(dir)
	if err != nil || keys.App != "" || keys.Encryption != cfg.EncryptionKey {
		t.Fatal("only generated secrets should be persisted", err)
	}
	delete(env, "PP_APP_SECRET")
	restart := LoadConfig(fakeEnv(env))
	if restart.PrepareInstallation(t.Context()) == nil {
		t.Fatal("a missing override must not be silently replaced")
	}
	if err := os.Remove(filepath.Join(dir, installationKeysFile)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, store.DBFileName), []byte("existing data"), 0600); err != nil {
		t.Fatal(err)
	}
	if restart.PrepareInstallation(t.Context()) == nil {
		t.Fatal("existing database must require the original keys")
	}
}

func TestSetupCodeExpiration(t *testing.T) {
	r := databaseRuntime{cfg: Config{SetupToken: strings.Repeat("a", 64), setupCodeExpires: time.Now().Add(-time.Second)}}
	if err := r.validateSetupToken(r.cfg.SetupToken); err == nil {
		t.Fatal("expired code accepted")
	}
	r.cfg.setupCodeExpires = time.Now().Add(time.Minute)
	if err := r.validateSetupToken(r.cfg.SetupToken); err != nil {
		t.Fatal(err)
	}
	r.cfg.setupCodeExpires = time.Time{}
	if err := r.validateSetupToken(r.cfg.SetupToken); err != nil {
		t.Fatal("explicit token must continue to work", err)
	}
}

func TestBootstrapAfterCLICreatesSQLite(t *testing.T) {
	cfg := LoadConfig(fakeEnv(map[string]string{"PP_DATA_DIR": t.TempDir()}))
	st, err := cfg.OpenStore(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	if err := cfg.PrepareInstallation(t.Context()); err != nil {
		t.Fatal("first serve after a CLI migration must see the prepared keys", err)
	}
}
