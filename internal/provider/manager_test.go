package provider

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type testProvider struct {
	id string
	availableErr error
	items []Environment
}

func (p testProvider) Name() string { return p.id }
func (p testProvider) Available(context.Context) error { return p.availableErr }
func (p testProvider) List(context.Context) ([]Environment, error) { return p.items, nil }
func (p testProvider) Inspect(_ context.Context, id string) (Environment, error) {
	for _, item := range p.items { if item.ID == id { return item, nil } }
	return Environment{}, errors.New("not found")
}

func TestManagerIDsAndGetAreNormalized(t *testing.T) {
	m, err := NewManager(testProvider{id:"Incus"}, testProvider{id:"OpenNebula"})
	if err != nil { t.Fatal(err) }
	if got, want := m.IDs(), []string{"incus", "opennebula"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("IDs() = %v, want %v", got, want)
	}
	if _, err := m.Get(" INCUS "); err != nil { t.Fatalf("Get() failed: %v", err) }
}

func TestManagerRejectsDuplicateAndEmptyProviders(t *testing.T) {
	if _, err := NewManager(testProvider{id:"incus"}, testProvider{id:"INCUS"}); err == nil {
		t.Fatal("expected duplicate provider error")
	}
	if _, err := NewManager(testProvider{id:" "}); err == nil {
		t.Fatal("expected empty provider error")
	}
}

func TestManagerDiscoverAndAvailability(t *testing.T) {
	item := testProvider{id:"incus", items:[]Environment{{ID:"c1", Name:"dev"}}}
	m, err := NewManager(item)
	if err != nil { t.Fatal(err) }
	got, err := m.Discover(context.Background(), "incus")
	if err != nil || len(got) != 1 || got[0].ID != "c1" { t.Fatalf("Discover() = %#v, %v", got, err) }

	unavailable, _ := NewManager(testProvider{id:"offline", availableErr:errors.New("missing binary")})
	if _, err := unavailable.Discover(context.Background(), "offline"); err == nil {
		t.Fatal("expected unavailable provider error")
	}
}
