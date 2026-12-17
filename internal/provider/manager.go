package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Descriptor is the stable, user-facing description of a provider integration.
type Descriptor struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Category     string   `json:"category"`
	Capabilities []string `json:"capabilities"`
}

// Manager owns the provider adapters used by LinuxVerse Core.
type Manager struct {
	providers map[string]Provider
}

func NewManager(items ...Provider) (*Manager, error) {
	m := &Manager{providers: make(map[string]Provider, len(items))}
	for _, item := range items {
		if item == nil {
			return nil, errors.New("provider cannot be nil")
		}
		id := strings.ToLower(strings.TrimSpace(item.Name()))
		if id == "" {
			return nil, errors.New("provider name cannot be empty")
		}
		if _, exists := m.providers[id]; exists {
			return nil, fmt.Errorf("provider %q is registered more than once", id)
		}
		m.providers[id] = item
	}
	return m, nil
}

func (m *Manager) IDs() []string {
	ids := make([]string, 0, len(m.providers))
	for id := range m.providers {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (m *Manager) Get(id string) (Provider, error) {
	id = strings.ToLower(strings.TrimSpace(id))
	item, ok := m.providers[id]
	if !ok {
		return nil, fmt.Errorf("unknown provider %q (available: %s)", id, strings.Join(m.IDs(), ", "))
	}
	return item, nil
}

func (m *Manager) Discover(ctx context.Context, id string) ([]Environment, error) {
	item, err := m.Get(id)
	if err != nil {
		return nil, err
	}
	if err := item.Available(ctx); err != nil {
		return nil, fmt.Errorf("provider %s is unavailable: %w", id, err)
	}
	environments, err := item.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("discover environments with %s: %w", id, err)
	}
	return environments, nil
}

func (m *Manager) Inspect(ctx context.Context, id, reference string) (Environment, error) {
	item, err := m.Get(id)
	if err != nil {
		return Environment{}, err
	}
	if err := item.Available(ctx); err != nil {
		return Environment{}, fmt.Errorf("provider %s is unavailable: %w", id, err)
	}
	result, err := item.Inspect(ctx, reference)
	if err != nil {
		return Environment{}, fmt.Errorf("inspect environment with %s: %w", id, err)
	}
	return result, nil
}

func (m *Manager) Status(ctx context.Context) []ProviderStatus {
	result := make([]ProviderStatus, 0, len(m.providers))
	for _, id := range m.IDs() {
		item := m.providers[id]
		status := ProviderStatus{ID: id, Available: false, Actions: []Action{}}
		if capable, ok := item.(LifecycleProvider); ok {
			status.Actions = append(status.Actions, capable.Actions()...)
		}
		if err := item.Available(ctx); err != nil {
			status.Error = err.Error()
		} else {
			status.Available = true
		}
		result = append(result, status)
	}
	return result
}

// ProviderStatus is a point-in-time availability check, not a connection claim.
type ProviderStatus struct {
	ID        string   `json:"id"`
	Available bool     `json:"available"`
	Error     string   `json:"error,omitempty"`
	Actions   []Action `json:"actions"`
}
