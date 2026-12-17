// Package core coordinates provider adapters and the local environment registry.
package core

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Reaccionador2Jeje/LinuxVerse/internal/provider"
	"github.com/Reaccionador2Jeje/LinuxVerse/internal/registry"
)

// Engine is the coordination boundary shared by the CLI and LinuxVerse Home.
type Engine struct {
	providers *provider.Manager
	registry  *registry.Store
}

type SyncResult struct {
	Provider string `json:"provider"`
	Imported int    `json:"imported"`
	Skipped  int    `json:"skipped"`
	Total    int    `json:"total"`
}

func New(providers *provider.Manager, store *registry.Store) (*Engine, error) {
	if providers == nil {
		return nil, errors.New("provider manager is required")
	}
	if store == nil {
		return nil, errors.New("environment registry is required")
	}
	return &Engine{providers: providers, registry: store}, nil
}

func (e *Engine) ProviderStatus(ctx context.Context) []provider.ProviderStatus {
	return e.providers.Status(ctx)
}

func (e *Engine) Discover(ctx context.Context, providerID string) ([]provider.Environment, error) {
	return e.providers.Discover(ctx, providerID)
}

func (e *Engine) Inspect(ctx context.Context, providerID, reference string) (provider.Environment, error) {
	return e.providers.Inspect(ctx, providerID, reference)
}

func (e *Engine) Environments() ([]registry.Environment, error) {
	return e.registry.List()
}

// Perform resolves a local registry name/ID and delegates a declared lifecycle action.
func (e *Engine) Perform(ctx context.Context, action provider.Action, environmentName string) (registry.Environment, error) {
	environmentName = strings.TrimSpace(environmentName)
	if environmentName == "" {
		return registry.Environment{}, errors.New("environment name or ID is required")
	}
	items, err := e.registry.List()
	if err != nil {
		return registry.Environment{}, err
	}
	for _, item := range items {
		if strings.EqualFold(item.Name, environmentName) || item.ID == environmentName {
			if err := e.providers.Perform(ctx, item.Provider, action, item.Reference); err != nil {
				return item, err
			}
			return item, nil
		}
	}
	return registry.Environment{}, fmt.Errorf("environment %q is not registered locally; run 'linuxverse env sync' first", environmentName)
}

// Sync imports provider-owned environment references into the local registry.
// It is idempotent for a provider/reference pair and never changes provider state.
func (e *Engine) Sync(ctx context.Context, providerID string) (SyncResult, error) {
	providerID = strings.ToLower(strings.TrimSpace(providerID))
	discovered, err := e.providers.Discover(ctx, providerID)
	if err != nil {
		return SyncResult{}, err
	}
	existing, err := e.registry.List()
	if err != nil {
		return SyncResult{}, err
	}
	result := SyncResult{Provider: providerID, Total: len(discovered)}
	for _, item := range discovered {
		registered := false
		for _, current := range existing {
			if strings.EqualFold(current.Provider, providerID) && current.Reference == item.ID {
				registered = true
				break
			}
		}
		if registered {
			result.Skipped++
			continue
		}

		name := strings.TrimSpace(item.Name)
		if name == "" {
			name = item.ID
		}
		nameTaken := func(candidate string) bool {
			for _, current := range existing {
				if strings.EqualFold(current.Name, candidate) {
					return true
				}
			}
			return false
		}
		if nameTaken(name) {
			name = providerID + "/" + name
		}
		if nameTaken(name) {
			name = fmt.Sprintf("%s (%s)", name, item.ID)
		}
		entry := registry.Environment{
			Name: name, Provider: providerID, Reference: item.ID, Metadata: item.Metadata,
		}
		if err := e.registry.Add(entry); err != nil {
			return result, fmt.Errorf("register discovered environment %q: %w", item.Name, err)
		}
		existing = append(existing, entry)
		result.Imported++
	}
	return result, nil
}
