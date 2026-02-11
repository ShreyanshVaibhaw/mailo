package crypto

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters
const (
	argonTime    = 3
	argonMemory  = 64 * 1024 // 64 MB
	argonThreads = 4
	argonKeyLen  = 32
	saltLen      = 16
)

var (
	ErrVaultLocked     = errors.New("vault is locked")
	ErrInvalidPassword = errors.New("invalid password")
)

// Vault manages the KEK/DEK encryption model.
//
// Password -> Argon2id -> KEK (key encryption key)
// KEK encrypts/decrypts the DEK (data encryption key)
// DEK is used for all AES-256-GCM operations on data
type Vault struct {
	mu  sync.RWMutex
	dek []byte // in-memory DEK, cleared on lock
}

func NewVault() *Vault {
	return &Vault{}
}

// Setup creates a new vault: generates a random DEK, derives KEK from
// password, encrypts the DEK with the KEK, and returns the encrypted
// DEK blob + salt for persistence.
func (v *Vault) Setup(password string) (salt, encryptedDEK []byte, err error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	// Generate salt for Argon2id
	salt = make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, nil, fmt.Errorf("generating salt: %w", err)
	}

	// Derive KEK from password
	kek := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	defer wipe(kek)

	// Generate random DEK
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		return nil, nil, fmt.Errorf("generating DEK: %w", err)
	}

	// Encrypt DEK with KEK
	encryptedDEK, err = Encrypt(dek, kek)
	if err != nil {
		wipe(dek)
		return nil, nil, fmt.Errorf("encrypting DEK: %w", err)
	}

	// Keep DEK in memory
	v.dek = dek

	return salt, encryptedDEK, nil
}

// Unlock derives the KEK from the password and decrypts the stored DEK.
func (v *Vault) Unlock(password string, salt, encryptedDEK []byte) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	// Derive KEK from password
	kek := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	defer wipe(kek)

	// Decrypt DEK with KEK
	dek, err := Decrypt(encryptedDEK, kek)
	if err != nil {
		return ErrInvalidPassword
	}

	if len(dek) != 32 {
		wipe(dek)
		return ErrInvalidPassword
	}

	v.dek = dek
	return nil
}

// Lock wipes the DEK from memory.
func (v *Vault) Lock() {
	v.mu.Lock()
	defer v.mu.Unlock()

	wipe(v.dek)
	v.dek = nil
}

// IsLocked returns whether the vault is currently locked.
func (v *Vault) IsLocked() bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.dek == nil
}

// DEK returns a copy of the data encryption key. Returns error if locked.
func (v *Vault) DEK() ([]byte, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()

	if v.dek == nil {
		return nil, ErrVaultLocked
	}

	key := make([]byte, len(v.dek))
	copy(key, v.dek)
	return key, nil
}

// ChangePassword re-encrypts the DEK with a new KEK derived from the new password.
// The vault must be unlocked.
func (v *Vault) ChangePassword(newPassword string) (salt, encryptedDEK []byte, err error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.dek == nil {
		return nil, nil, ErrVaultLocked
	}

	// Generate new salt
	salt = make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, nil, fmt.Errorf("generating salt: %w", err)
	}

	// Derive new KEK
	kek := argon2.IDKey([]byte(newPassword), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	defer wipe(kek)

	// Encrypt existing DEK with new KEK
	encryptedDEK, err = Encrypt(v.dek, kek)
	if err != nil {
		return nil, nil, fmt.Errorf("encrypting DEK: %w", err)
	}

	return salt, encryptedDEK, nil
}

// VerifyPassword checks if the password can derive the correct KEK to decrypt the DEK.
func (v *Vault) VerifyPassword(password string, salt, encryptedDEK []byte) bool {
	kek := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	defer wipe(kek)

	dek, err := Decrypt(encryptedDEK, kek)
	if err != nil {
		return false
	}

	v.mu.RLock()
	defer v.mu.RUnlock()

	if v.dek == nil {
		wipe(dek)
		return len(dek) == 32
	}

	match := subtle.ConstantTimeCompare(dek, v.dek) == 1
	wipe(dek)
	return match
}

// Wipe zeroes out a byte slice. Exported for use by other packages.
func Wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// wipe is an internal alias for backwards compatibility.
func wipe(b []byte) { Wipe(b) }
