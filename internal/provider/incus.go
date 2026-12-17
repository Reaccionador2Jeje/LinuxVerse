package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Incus adapts an existing local Incus installation to the LinuxVerse provider contract.
// The adapter discovers, inspects, and performs the explicitly declared lifecycle actions.
type Incus struct {
	Binary string
}

type incusInstance struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Type   string `json:"type"`
	Architecture string `json:"architecture"`
}

func (p Incus) Name() string { return "incus" }

func (p Incus) Actions() []Action {
	return []Action{ActionStart, ActionStop, ActionRestart}
}

func (p Incus) Perform(ctx context.Context, action Action, reference string) error {
	reference = strings.TrimSpace(reference)
	if reference == "" {
		return errors.New("Incus instance name cannot be empty")
	}
	var args []string
	switch action {
	case ActionStart:
		args = []string{"start", reference}
	case ActionStop:
		args = []string{"stop", reference}
	case ActionRestart:
		args = []string{"restart", reference}
	default:
		return fmt.Errorf("%w: incus does not support %q", ErrUnsupportedAction, action)
	}
	cmd := exec.CommandContext(ctx, p.binary(), args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if message != "" {
			return fmt.Errorf("Incus command failed: %s", message)
		}
		return fmt.Errorf("run Incus %s: %w", action, err)
	}
	return nil
}

func (p Incus) binary() string {
	if strings.TrimSpace(p.Binary) != "" {
		return p.Binary
	}
	return "incus"
}

func (p Incus) Available(ctx context.Context) error {
	if _, err := exec.LookPath(p.binary()); err != nil {
		return fmt.Errorf("Incus executable %q was not found in PATH", p.binary())
	}
	_, err := p.list(ctx)
	return err
}

func (p Incus) List(ctx context.Context) ([]Environment, error) {
	items, err := p.list(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]Environment, 0, len(items))
	for _, item := range items {
		result = append(result, Environment{
			ID: item.Name,
			Name: item.Name,
			Status: item.Status,
			Metadata: map[string]string{
				"type": item.Type,
				"architecture": item.Architecture,
			},
		})
	}
	return result, nil
}

func (p Incus) Inspect(ctx context.Context, id string) (Environment, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Environment{}, errors.New("Incus instance name cannot be empty")
	}
	items, err := p.List(ctx)
	if err != nil {
		return Environment{}, err
	}
	for _, item := range items {
		if item.ID == id || item.Name == id {
			return item, nil
		}
	}
	return Environment{}, fmt.Errorf("Incus instance %q was not found", id)
}

func (p Incus) list(ctx context.Context) ([]incusInstance, error) {
	cmd := exec.CommandContext(ctx, p.binary(), "list", "--format=json")
	output, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			message := strings.TrimSpace(string(exitErr.Stderr))
			if message != "" {
				return nil, fmt.Errorf("Incus list failed: %s", message)
			}
		}
		return nil, fmt.Errorf("run Incus list: %w", err)
	}
	var items []incusInstance
	if err := json.Unmarshal(output, &items); err != nil {
		return nil, fmt.Errorf("decode Incus instance list: %w", err)
	}
	return items, nil
}
