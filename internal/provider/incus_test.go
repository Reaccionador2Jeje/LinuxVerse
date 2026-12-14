package provider

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestIncusListAndInspect(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "incus")
	script := "#!/bin/sh\nprintf '%s' '[{\"name\":\"devbox\",\"status\":\"Running\",\"type\":\"container\",\"architecture\":\"x86_64\"}]'\n"
	if err := os.WriteFile(binary, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	p := Incus{Binary: binary}
	items, err := p.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Name != "devbox" || items[0].Status != "Running" {
		t.Fatalf("unexpected environments: %#v", items)
	}
	got, err := p.Inspect(context.Background(), "devbox")
	if err != nil || got.ID != "devbox" {
		t.Fatalf("inspect result = %#v, error = %v", got, err)
	}
}
