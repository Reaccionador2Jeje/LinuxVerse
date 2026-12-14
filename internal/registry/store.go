// Package registry stores LinuxVerse environment metadata.
package registry

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Environment is a registered reference to an environment owned by a provider.
var ErrAlreadyExists = errors.New("environment already exists")

type Environment struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Provider  string            `json:"provider"`
	Reference string            `json:"reference"`
	CreatedAt time.Time         `json:"created_at"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// Store persists environment registrations in a local JSON file.
type Store struct { Path string }

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil { return "", fmt.Errorf("locate user config directory: %w", err) }
	return filepath.Join(dir, "linuxverse", "registry.json"), nil
}

func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" { return nil, errors.New("registry path cannot be empty") }
	return &Store{Path:path}, nil
}

func (s *Store) List() ([]Environment, error) {
	data, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) { return []Environment{}, nil }
	if err != nil { return nil, fmt.Errorf("read registry: %w", err) }
	var environments []Environment
	if err := json.Unmarshal(data, &environments); err != nil {
		return nil, fmt.Errorf("decode registry %q: %w", s.Path, err)
	}
	if environments == nil { environments = []Environment{} }
	return environments, nil
}

func (s *Store) Add(env Environment) error {
	env.Name = strings.TrimSpace(env.Name)
	env.Provider = strings.ToLower(strings.TrimSpace(env.Provider))
	env.Reference = strings.TrimSpace(env.Reference)
	if env.Name == "" || env.Provider == "" || env.Reference == "" {
		return errors.New("name, provider and reference are required")
	}
	environments, err := s.List()
	if err != nil { return err }
	for _, existing := range environments {
		if strings.EqualFold(existing.Name, env.Name) {
			return fmt.Errorf("%w: %q", ErrAlreadyExists, env.Name)
		}
	}
	if env.ID == "" { env.ID = slug(env.Name) }
	if env.CreatedAt.IsZero() { env.CreatedAt = time.Now().UTC() }
	environments = append(environments, env)
	data, err := json.MarshalIndent(environments, "", "  ")
	if err != nil { return fmt.Errorf("encode registry: %w", err) }
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return fmt.Errorf("create registry directory: %w", err)
	}
	tmp := s.Path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("write registry: %w", err)
	}
	if err := os.Rename(tmp, s.Path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("save registry: %w", err)
	}
	return nil
}

func slug(value string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(value) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r); lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-'); lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
