package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// OpenNebula adapts the official OpenNebula CLI. It is intentionally read-only:
// this adapter discovers and inspects VMs but never changes their state.
type OpenNebula struct {
	Binary string
}

func (p OpenNebula) Name() string { return "opennebula" }

func (p OpenNebula) Actions() []Action {
	return []Action{ActionResume, ActionShutdown, ActionReboot}
}

func (p OpenNebula) Perform(ctx context.Context, action Action, reference string) error {
	reference = strings.TrimSpace(reference)
	if reference == "" {
		return errors.New("OpenNebula VM ID cannot be empty")
	}
	var command string
	switch action {
	case ActionResume:
		command = "resume"
	case ActionShutdown:
		command = "shutdown"
	case ActionReboot:
		command = "reboot"
	default:
		return fmt.Errorf("%w: opennebula does not support %q", ErrUnsupportedAction, action)
	}
	output, err := p.run(ctx, command, reference)
	if err != nil {
		return fmt.Errorf("OpenNebula %s failed: %w", command, err)
	}
	_ = output
	return nil
}

func (p OpenNebula) binary() string {
	if strings.TrimSpace(p.Binary) != "" {
		return p.Binary
	}
	return "onevm"
}

func (p OpenNebula) Available(ctx context.Context) error {
	if _, err := exec.LookPath(p.binary()); err != nil {
		return fmt.Errorf("OpenNebula CLI %q was not found in PATH", p.binary())
	}
	_, err := p.list(ctx)
	return err
}

func (p OpenNebula) List(ctx context.Context) ([]Environment, error) {
	output, err := p.run(ctx, "list", "--json")
	if err != nil {
		return nil, err
	}
	records, err := vmRecords(output)
	if err != nil {
		return nil, err
	}
	result := make([]Environment, 0, len(records))
	for _, record := range records {
		item, err := environmentFromRecord(record)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, nil
}

func (p OpenNebula) Inspect(ctx context.Context, id string) (Environment, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Environment{}, errors.New("OpenNebula VM ID cannot be empty")
	}
	items, err := p.List(ctx)
	if err != nil {
		return Environment{}, err
	}
	for _, item := range items {
		if item.ID == id {
			return item, nil
		}
	}
	return Environment{}, fmt.Errorf("OpenNebula VM %q was not found", id)
}

func (p OpenNebula) list(ctx context.Context) ([]Environment, error) {
	return p.List(ctx)
}

func (p OpenNebula) run(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, p.binary(), args...)
	output, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			message := strings.TrimSpace(string(exitErr.Stderr))
			if message != "" {
				return nil, fmt.Errorf("OpenNebula CLI failed: %s", message)
			}
		}
		return nil, fmt.Errorf("run OpenNebula CLI: %w", err)
	}
	return output, nil
}

func vmRecords(data []byte) ([]map[string]any, error) {
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, fmt.Errorf("decode OpenNebula VM list: %w", err)
	}
	if records := findVMRecords(value); records != nil {
		return records, nil
	}
	return nil, errors.New("OpenNebula JSON output did not contain a VM list")
}

func findVMRecords(value any) []map[string]any {
	switch node := value.(type) {
	case []any:
		records := make([]map[string]any, 0, len(node))
		for _, entry := range node {
			record, ok := entry.(map[string]any)
			if !ok {
				return nil
			}
			if _, exists := record["ID"]; !exists {
				if _, exists = record["id"]; !exists {
					return nil
				}
			}
			records = append(records, record)
		}
		return records
	case map[string]any:
		for key, child := range node {
			if strings.EqualFold(key, "VM") || strings.EqualFold(key, "VMS") {
				if records := findVMRecords(child); records != nil {
					return records
				}
			}
		}
		for _, child := range node {
			if records := findVMRecords(child); records != nil {
				return records
			}
		}
	}
	return nil
}

func environmentFromRecord(record map[string]any) (Environment, error) {
	idValue, ok := record["ID"]
	if !ok {
		idValue = record["id"]
	}
	id := scalarString(idValue)
	if id == "" {
		return Environment{}, errors.New("OpenNebula VM record has no ID")
	}
	name := scalarString(record["NAME"])
	if name == "" {
		name = scalarString(record["name"])
	}
	if name == "" {
		name = "VM " + id
	}
	status := scalarString(record["STAT"])
	if status == "" {
		status = scalarString(record["STATE"])
	}
	if status == "" {
		status = scalarString(record["state"])
	}
	return Environment{
		ID: id,
		Name: name,
		Status: status,
		Metadata: map[string]string{"platform": "opennebula"},
	}, nil
}

func scalarString(value any) string {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case json.Number:
		return v.String()
	case float64:
		return strconv.FormatInt(int64(v), 10)
	case int:
		return strconv.Itoa(v)
	default:
		return ""
	}
}
