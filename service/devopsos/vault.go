package devopsos

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

type VaultService struct {
	storage *StorageManager
	key     []byte
}

var GlobalVault *VaultService

// InitVault initializes the vault service with a master encryption key stored separately
func InitVault(storage *StorageManager) (*VaultService, error) {
	keyFile := filepath.Join(storage.EnvironmentsPath, "vault.key")
	var key []byte

	if _, err := os.Stat(keyFile); os.IsNotExist(err) {
		// Generate 32-byte AES key
		key = make([]byte, 32)
		if _, err := io.ReadFull(rand.Reader, key); err != nil {
			return nil, fmt.Errorf("failed to generate random vault key: %w", err)
		}
		// Save with restrictive permissions 0600
		if err := os.WriteFile(keyFile, key, 0600); err != nil {
			return nil, fmt.Errorf("failed to write vault key file: %w", err)
		}
	} else {
		var err error
		key, err = os.ReadFile(keyFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read vault key file: %w", err)
		}
		if len(key) != 32 {
			return nil, errors.New("invalid vault key length, expected 32 bytes")
		}
	}

	vs := &VaultService{
		storage: storage,
		key:     key,
	}
	GlobalVault = vs
	return vs, nil
}

func (v *VaultService) encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (v *VaultService) decrypt(ciphertextBase64 string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertextBase64)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}
	nonce, cipherbytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, cipherbytes, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

func (v *VaultService) ListCredentials() ([]Credential, error) {
	var creds []Credential
	if err := v.storage.DB.Find(&creds).Error; err != nil {
		return nil, err
	}
	// Never return encrypted values in API responses
	for i := range creds {
		creds[i].EncryptedValue = ""
	}
	return creds, nil
}

func (v *VaultService) CreateCredential(req CredentialRequest) (*Credential, error) {
	if req.Name == "" || req.Value == "" {
		return nil, errors.New("name and value are required")
	}
	if req.Type != CredTypeSSHKey && req.Type != CredTypePassword && req.Type != CredTypeToken {
		return nil, fmt.Errorf("unsupported credential type: %s (supported: ssh_key, password, token)", req.Type)
	}

	encryptedVal, err := v.encrypt(req.Value)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt credential: %w", err)
	}

	cred := Credential{
		ID:             fmt.Sprintf("cred-%s", uuid.New().String()[:8]),
		Name:           req.Name,
		Type:           req.Type,
		Description:    req.Description,
		EncryptedValue: encryptedVal,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := v.storage.DB.Create(&cred).Error; err != nil {
		return nil, err
	}

	cred.EncryptedValue = "" // redact for return
	return &cred, nil
}

func (v *VaultService) UpdateCredential(id string, req CredentialRequest) (*Credential, error) {
	var cred Credential
	if err := v.storage.DB.First(&cred, "id = ?", id).Error; err != nil {
		return nil, err
	}

	cred.Name = req.Name
	cred.Description = req.Description
	if req.Type != "" {
		cred.Type = req.Type
	}
	if req.Value != "" {
		encryptedVal, err := v.encrypt(req.Value)
		if err != nil {
			return nil, fmt.Errorf("failed to encrypt credential: %w", err)
		}
		cred.EncryptedValue = encryptedVal
	}
	cred.UpdatedAt = time.Now()

	if err := v.storage.DB.Save(&cred).Error; err != nil {
		return nil, err
	}

	cred.EncryptedValue = ""
	return &cred, nil
}

func (v *VaultService) DeleteCredential(id string) error {
	return v.storage.DB.Delete(&Credential{}, "id = ?", id).Error
}

// ResolveSecret gets the plaintext secret strictly for execution time resolution
func (v *VaultService) ResolveSecret(id string) (string, error) {
	var cred Credential
	if err := v.storage.DB.First(&cred, "id = ?", id).Error; err != nil {
		return "", err
	}
	return v.decrypt(cred.EncryptedValue)
}
