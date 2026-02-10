package crypto

import (
	"fmt"
	"sync"
)

// Keyring stores encrypted credentials in memory.
// Credentials are encrypted with the vault's DEK (data encryption key)
// and only decrypted on demand.
type Keyring struct {
	mu    sync.RWMutex
	vault *Vault
	store map[string][]byte // account ID -> encrypted bytes
}

// Credential holds IMAP/SMTP login details.
type Credential struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewKeyring(vault *Vault) *Keyring {
	return &Keyring{
		vault: vault,
		store: make(map[string][]byte),
	}
}

// Store encrypts and stores a credential for the given account ID.
func (k *Keyring) Store(accountID string, cred *Credential) ([]byte, error) {
	k.mu.Lock()
	defer k.mu.Unlock()

	dek, err := k.vault.DEK()
	if err != nil {
		return nil, fmt.Errorf("getting DEK: %w", err)
	}
	defer wipe(dek)

	plaintext := cred.Username + "\x00" + cred.Password
	encrypted, err := Encrypt([]byte(plaintext), dek)
	if err != nil {
		return nil, fmt.Errorf("encrypting credential: %w", err)
	}

	k.store[accountID] = encrypted
	return encrypted, nil
}

// Load loads an encrypted credential blob into the keyring cache.
func (k *Keyring) Load(accountID string, encrypted []byte) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.store[accountID] = encrypted
}

// Retrieve decrypts and returns the credential for the given account ID.
func (k *Keyring) Retrieve(accountID string) (*Credential, error) {
	k.mu.RLock()
	encrypted, ok := k.store[accountID]
	k.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("no credential found for account %s", accountID)
	}

	dek, err := k.vault.DEK()
	if err != nil {
		return nil, fmt.Errorf("getting DEK: %w", err)
	}
	defer wipe(dek)

	plaintext, err := DecryptString(encrypted, dek)
	if err != nil {
		return nil, fmt.Errorf("decrypting credential: %w", err)
	}

	for i := 0; i < len(plaintext); i++ {
		if plaintext[i] == 0 {
			return &Credential{
				Username: plaintext[:i],
				Password: plaintext[i+1:],
			}, nil
		}
	}

	return nil, fmt.Errorf("invalid credential format for account %s", accountID)
}

// Remove deletes a credential from the keyring.
func (k *Keyring) Remove(accountID string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	delete(k.store, accountID)
}

// Clear wipes all credentials from the keyring (on vault lock).
func (k *Keyring) Clear() {
	k.mu.Lock()
	defer k.mu.Unlock()

	for id, data := range k.store {
		wipe(data)
		delete(k.store, id)
	}
}
