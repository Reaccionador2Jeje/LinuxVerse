// Package provider defines the contract implemented by Linux execution backends.
package provider

import "context"

// Environment describes an environment managed by an execution provider.
type Environment struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Status   string            `json:"status,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Provider is the boundary between LinuxVerse Core and an execution backend.
// Implementations may connect to Incus, NELRoot, or other compatible systems.
type Provider interface {
	Name() string
	Available(ctx context.Context) error
	List(ctx context.Context) ([]Environment, error)
	Inspect(ctx context.Context, id string) (Environment, error)
}
