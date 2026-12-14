package registry

import (
	"path/filepath"
	"testing"
)

func TestAddAndList(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "registry.json"))
	if err != nil { t.Fatal(err) }
	if err := store.Add(Environment{Name:"Development", Provider:"Incus", Reference:"dev-01"}); err != nil { t.Fatal(err) }
	items, err := store.List()
	if err != nil { t.Fatal(err) }
	if len(items) != 1 { t.Fatalf("expected one environment, got %d", len(items)) }
	if items[0].ID != "development" || items[0].Provider != "incus" {
		t.Fatalf("unexpected environment: %#v", items[0])
	}
}

func TestRejectDuplicateNames(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "registry.json"))
	if err != nil { t.Fatal(err) }
	if err := store.Add(Environment{Name:"Dev", Provider:"incus", Reference:"one"}); err != nil { t.Fatal(err) }
	if err := store.Add(Environment{Name:"dev", Provider:"incus", Reference:"two"}); err == nil {
		t.Fatal("expected duplicate name to be rejected")
	}
}
