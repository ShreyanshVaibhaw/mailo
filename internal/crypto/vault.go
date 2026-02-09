package crypto

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters — tuned for low-memory environments
const (
	argonTime    = 3
	argonMemory  = 64 * 1024 // 64 MB
	argonThreads = 4
	argonKeyLen  = 32
	saltLen      = 16
)

var (
	ErrVaultLocked    = errors.New("vault is locked")
	ErrInvalidPassword = errors.New("invalid password")
	ErrVaultExists     = errors.New("vault already initialized")
	ErrVaultNotFound   = errors.New("vault not initialized")
)

// Vault manages the app-level password and master encryption key.
// The master key is derived from the user's password via Argon2id,
// then used for all AES-256-GCM operations.
type Vault struct {
	mu        sync.RWMutex
	masterKey []byte // cleared on lock
	locked    bool
}

// VaultData is persisted to SQLite — it stores the password hash
// so we can verify unlock attempts without storing the master key.
type VaultData struct {
	Salt       string `json:"salt"`        // base64-encoded salt
	KeyHash    string `json:"key_hash"`    // base64(argon2id(password, salt2))
	VerifySalt string `json:"verify_salt"` // separate salt for verification hash
}

func NewVault() *Vault {
	return &Vault{locked: true}
}

// Initialize creates a new vault with the given password.
// Returns VaultData to be persisted and the derived master key.
func (v *Vault) Initialize(password string) (*VaultData, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	// Generate salt for key derivation
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("generating salt: %w", err)
	}

	// Derive master key
	masterKey := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	// Generate separate salt for verification hash
	verifySalt := make([]byte, saltLen)
	if _, err := rand.Read(verifySalt); err != nil {
		return nil, fmt.Errorf("generating verify salt: %w", err)
	}

	// Create verification hash (hash of the master key with a different salt)
	keyHash := argon2.IDKey(masterKey, verifySalt, argonTime, argonMemory, argonThreads, argonKeyLen)

	v.masterKey = masterKey
	v.locked = false

	return &VaultData{
		Salt:       base64.StdEncoding.EncodeToString(salt),
		KeyHash:    base64.StdEncoding.EncodeToString(keyHash),
		VerifySalt: base64.StdEncoding.EncodeToString(verifySalt),
	}, nil
}

// Unlock verifies the password and unlocks the vault.
func (v *Vault) Unlock(password string, data *VaultData) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	salt, err := base64.StdEncoding.DecodeString(data.Salt)
	if err != nil {
		return fmt.Errorf("decoding salt: %w", err)
	}

	verifySalt, err := base64.StdEncoding.DecodeString(data.VerifySalt)
	if err != nil {
		return fmt.Errorf("decoding verify salt: %w", err)
	}

	storedHash, err := base64.StdEncoding.DecodeString(data.KeyHash)
	if err != nil {
		return fmt.Errorf("decoding key hash: %w", err)
	}

	// Derive master key from password
	masterKey := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	// Verify by hashing the derived key with the verify salt
	keyHash := argon2.IDKey(masterKey, verifySalt, argonTime, argonMemory, argonThreads, argonKeyLen)

	if subtle.ConstantTimeCompare(keyHash, storedHash) != 1 {
		return ErrInvalidPassword
	}

	v.masterKey = masterKey
	v.locked = false
	return nil
}

// Lock wipes the master key from memory and locks the vault.
func (v *Vault) Lock() {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.masterKey != nil {
		for i := range v.masterKey {
			v.masterKey[i] = 0
		}
		v.masterKey = nil
	}
	v.locked = true
}

// MasterKey returns the current master key. Returns error if locked.
func (v *Vault) MasterKey() ([]byte, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()

	if v.locked || v.masterKey == nil {
		return nil, ErrVaultLocked
	}

	key := make([]byte, len(v.masterKey))
	copy(key, v.masterKey)
	return key, nil
}

// IsLocked returns whether the vault is currently locked.
func (v *Vault) IsLocked() bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.locked
}

// ChangePassword re-encrypts the vault with a new password.
// The vault must be unlocked first.
func (v *Vault) ChangePassword(newPassword string) (*VaultData, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.locked {
		return nil, ErrVaultLocked
	}

	// Generate new salt
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("generating salt: %w", err)
	}

	// Derive new master key
	newMasterKey := argon2.IDKey([]byte(newPassword), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	// Generate new verification salt and hash
	verifySalt := make([]byte, saltLen)
	if _, err := rand.Read(verifySalt); err != nil {
		return nil, fmt.Errorf("generating verify salt: %w", err)
	}

	keyHash := argon2.IDKey(newMasterKey, verifySalt, argonTime, argonMemory, argonThreads, argonKeyLen)

	// Wipe old key
	for i := range v.masterKey {
		v.masterKey[i] = 0
	}

	v.masterKey = newMasterKey

	return &VaultData{
		Salt:       base64.StdEncoding.EncodeToString(salt),
		KeyHash:    base64.StdEncoding.EncodeToString(keyHash),
		VerifySalt: base64.StdEncoding.EncodeToString(verifySalt),
	}, nil
}
