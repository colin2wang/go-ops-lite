package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type SecretStore struct {
	mu       sync.Mutex
	filePath string
}

type Secrets struct {
	JWTSecret     string `json:"jwt_secret"`
	AdminPassword string `json:"admin_password"`
}

func NewSecretStore(dataDir string) (*SecretStore, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data dir: %w", err)
	}
	return &SecretStore{filePath: filepath.Join(dataDir, "secrets.json")}, nil
}

func (s *SecretStore) Load() (*Secrets, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read secrets file: %w", err)
	}

	var secrets Secrets
	if err := json.Unmarshal(data, &secrets); err != nil {
		return nil, fmt.Errorf("failed to parse secrets file: %w", err)
	}

	return &secrets, nil
}

func (s *SecretStore) Save(secrets *Secrets) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.MarshalIndent(secrets, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal secrets: %w", err)
	}

	if err := os.WriteFile(s.filePath, data, 0600); err != nil {
		return fmt.Errorf("failed to write secrets file: %w", err)
	}

	return nil
}
