package provider

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFakeCLI(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestIncusLifecycleActionsAreDispatchedAsArguments(t *testing.T) {
	log := filepath.Join(t.TempDir(), "args.log")
	binary := writeFakeCLI(t, "incus", `if [ "$1" = "list" ]; then
  printf '%s' '[{"name":"devbox","status":"Stopped","type":"container"}]'
  exit 0
fi
printf '%s\\n' "$@" > "$LOG_FILE"`)
	t.Setenv("LOG_FILE", log)

	manager, err := NewManager(Incus{Binary: binary})
	if err != nil { t.Fatal(err) }
	caps, err := manager.Capabilities("incus")
	if err != nil || !caps.Supports(ActionStart) || !caps.Supports(ActionStop) || !caps.Supports(ActionRestart) {
		t.Fatalf("capabilities = %#v, error = %v", caps, err)
	}
	if err := manager.Perform(context.Background(), "incus", ActionStart, "devbox"); err != nil {
		t.Fatal(err)
	}
	args, err := os.ReadFile(log)
	if err != nil { t.Fatal(err) }
	if got := strings.TrimSpace(string(args)); got != "start\ndevbox" {
		t.Fatalf("command args = %q", got)
	}
	if err := manager.Perform(context.Background(), "incus", ActionResume, "devbox"); err == nil {
		t.Fatal("expected unsupported action to be rejected")
	}
}

func TestOpenNebulaLifecycleUsesGracefulActions(t *testing.T) {
	log := filepath.Join(t.TempDir(), "args.log")
	binary := writeFakeCLI(t, "onevm", `if [ "$1" = "list" ]; then
  printf '%s' '[{"ID":"42","NAME":"test-vm","STAT":"RUNNING"}]'
  exit 0
fi
printf '%s\\n' "$@" > "$LOG_FILE"`)
	t.Setenv("LOG_FILE", log)

	manager, err := NewManager(OpenNebula{Binary: binary})
	if err != nil { t.Fatal(err) }
	caps, err := manager.Capabilities("opennebula")
	if err != nil || !caps.Supports(ActionResume) || !caps.Supports(ActionShutdown) || !caps.Supports(ActionReboot) {
		t.Fatalf("capabilities = %#v, error = %v", caps, err)
	}
	if err := manager.Perform(context.Background(), "opennebula", ActionShutdown, "42"); err != nil {
		t.Fatal(err)
	}
	args, err := os.ReadFile(log)
	if err != nil { t.Fatal(err) }
	if got := strings.TrimSpace(string(args)); got != "shutdown\n42" {
		t.Fatalf("command args = %q", got)
	}
}
