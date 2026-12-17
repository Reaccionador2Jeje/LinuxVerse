package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Action is a narrowly-scoped operation supported by a provider adapter.
type Action string

const (
	ActionStart    Action = "start"
	ActionStop     Action = "stop"
	ActionRestart  Action = "restart"
	ActionResume   Action = "resume"
	ActionShutdown Action = "shutdown"
	ActionReboot   Action = "reboot"
)

// LifecycleProvider is optional: read-only providers need not implement it.
type LifecycleProvider interface {
	Provider
	Actions() []Action
	Perform(ctx context.Context, action Action, reference string) error
}

// Capabilities describes the lifecycle operations an adapter explicitly supports.
type Capabilities struct {
	Provider string   `json:"provider"`
	Actions  []Action `json:"actions"`
}

// Supports reports whether the action is explicitly declared by this adapter.
func (c Capabilities) Supports(action Action) bool {
	for _, candidate := range c.Actions {
		if candidate == action {
			return true
		}
	}
	return false
}

var ErrUnsupportedAction = errors.New("provider does not support this action")

func (m *Manager) Capabilities(id string) (Capabilities, error) {
	item, err := m.Get(id)
	if err != nil {
		return Capabilities{}, err
	}
	capable, ok := item.(LifecycleProvider)
	if !ok {
		return Capabilities{Provider: strings.ToLower(strings.TrimSpace(id)), Actions: []Action{}}, nil
	}
	actions := append([]Action(nil), capable.Actions()...)
	return Capabilities{Provider: strings.ToLower(strings.TrimSpace(id)), Actions: actions}, nil
}

// Perform checks availability, declared capabilities, and the target reference
// before dispatching a lifecycle operation to the provider adapter.
func (m *Manager) Perform(ctx context.Context, id string, action Action, reference string) error {
	item, err := m.Get(id)
	if err != nil {
		return err
	}
	capable, ok := item.(LifecycleProvider)
	if !ok || !containsAction(capable.Actions(), action) {
		return fmt.Errorf("%w: %s does not declare %q", ErrUnsupportedAction, id, action)
	}
	if strings.TrimSpace(reference) == "" {
		return errors.New("environment reference cannot be empty")
	}
	if err := item.Available(ctx); err != nil {
		return fmt.Errorf("provider %s is unavailable: %w", id, err)
	}
	if _, err := item.Inspect(ctx, reference); err != nil {
		return fmt.Errorf("validate target environment: %w", err)
	}
	if err := capable.Perform(ctx, action, reference); err != nil {
		return fmt.Errorf("%s %q on %s: %w", action, reference, id, err)
	}
	return nil
}

func containsAction(actions []Action, target Action) bool {
	for _, action := range actions {
		if action == target {
			return true
		}
	}
	return false
}
