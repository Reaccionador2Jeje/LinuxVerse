package provider

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenNebulaListAndInspect(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "onevm")
	script := "#!/bin/sh\nprintf '%s' '[{\"ID\":\"42\",\"NAME\":\"test-vm\",\"STAT\":\"RUNNING\"}]'\n"
	if err := os.WriteFile(binary, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	p := OpenNebula{Binary: binary}
	items, err := p.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != "42" || items[0].Name != "test-vm" || items[0].Status != "RUNNING" {
		t.Fatalf("unexpected environments: %#v", items)
	}
	got, err := p.Inspect(context.Background(), "42")
	if err != nil || got.Name != "test-vm" {
		t.Fatalf("inspect result = %#v, error = %v", got, err)
	}
}

func TestOpenNebulaNestedJSONPool(t *testing.T) {
	items, err := vmRecords([]byte(`{"VM_POOL":{"VM":[{"ID":7,"NAME":"nested","STATE":"RUNNING"}]}}`))
	if err != nil || len(items) != 1 {
		t.Fatalf("records = %#v, error = %v", items, err)
	}
	got, err := environmentFromRecord(items[0])
	if err != nil || got.ID != "7" || got.Name != "nested" {
		t.Fatalf("environment = %#v, error = %v", got, err)
	}
}
