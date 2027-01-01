package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"
	"sync"

	"scriptboard/src/internal/cred"
)

// StorageBackend is a script-scoped secure key-value store. Values are
// persisted inside an AES-256-GCM vault protected by a local 0600 key file
// (never triggering interactive Keychain prompts) and namespace-isolated.
type StorageBackend interface {
	Get(scriptID, key string) (string, bool)
	Set(scriptID, key, value string) error
	Delete(scriptID, key string) error
}

var (
	storageBackendMu sync.RWMutex
	storageBackend   StorageBackend
)

// SetDefaultStorageBackend registers the process-wide secure storage backend
// used by script sandboxes.
func SetDefaultStorageBackend(b StorageBackend) {
	storageBackendMu.Lock()
	storageBackend = b
	storageBackendMu.Unlock()
}

func getStorageBackend() StorageBackend {
	storageBackendMu.RLock()
	defer storageBackendMu.RUnlock()
	return storageBackend
}

// VaultStorage adapts cred.Vault (AES-256-GCM with a 0600 local master key file)
// into a namespaced StorageBackend. Unlike interactive OS Keychain writes on
// macOS, this never triggers a system permission prompt from background
// goroutines (which would block every sandbox waiting on the vault mutex).
// Keys are prefixed by a hash of scriptID so two scripts never collide.
type VaultStorage struct {
	vault *cred.Vault
}

func NewVaultStorage(dataDir string, backend cred.SecretBackend) (*VaultStorage, error) {
	if dataDir == "" {
		return nil, errors.New("storage: dataDir is required")
	}
	v, err := cred.NewVault(filepath.Join(dataDir, "secure-kv"), backend)
	if err != nil {
		return nil, err
	}
	return &VaultStorage{vault: v}, nil
}

func vaultKey(scriptID, key string) string {
	sum := sha256.Sum256([]byte(scriptID))
	return hex.EncodeToString(sum[:8]) + ":" + key
}

func (v *VaultStorage) Get(scriptID, key string) (string, bool) {
	p, ok, err := v.vault.GetSecret(vaultKey(scriptID, key))
	return p.Token, err == nil && ok
}

func (v *VaultStorage) Set(scriptID, key, value string) error {
	if strings.TrimSpace(key) == "" || len(key) > 128 || len(value) > 512*1024 {
		return errors.New("storage: invalid key or value size")
	}
	return v.vault.SetSecret(vaultKey(scriptID, key), cred.SecretPayload{Type: "kv", Token: value})
}

func (v *VaultStorage) Delete(scriptID, key string) error {
	return v.vault.DeleteSecret(vaultKey(scriptID, key))
}
