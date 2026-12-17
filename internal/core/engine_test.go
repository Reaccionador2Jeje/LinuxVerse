package core

import (
	"context"
	"testing"

	"github.com/Reaccionador2Jeje/LinuxVerse/internal/provider"
	"github.com/Reaccionador2Jeje/LinuxVerse/internal/registry"
)

type fakeProvider struct { id string; items []provider.Environment }
func (p fakeProvider) Name() string { return p.id }
func (p fakeProvider) Available(context.Context) error { return nil }
func (p fakeProvider) List(context.Context) ([]provider.Environment, error) { return p.items, nil }
func (p fakeProvider) Inspect(_ context.Context, id string) (provider.Environment, error) {
	for _, item := range p.items { if item.ID == id { return item, nil } }
	return provider.Environment{}, nil
}

func TestSyncImportsAndIsIdempotent(t *testing.T) {
	manager, err := provider.NewManager(fakeProvider{id:"incus", items:[]provider.Environment{
		{ID:"dev-1", Name:"dev", Metadata:map[string]string{"type":"container"}},
	}})
	if err != nil { t.Fatal(err) }
	store, err := registry.Open(t.TempDir()+"/registry.json")
	if err != nil { t.Fatal(err) }
	engine, err := New(manager, store)
	if err != nil { t.Fatal(err) }

	first, err := engine.Sync(context.Background(), "incus")
	if err != nil { t.Fatal(err) }
	if first.Imported != 1 || first.Skipped != 0 { t.Fatalf("first sync = %#v", first) }
	second, err := engine.Sync(context.Background(), "incus")
	if err != nil { t.Fatal(err) }
	if second.Imported != 0 || second.Skipped != 1 { t.Fatalf("second sync = %#v", second) }
	items, err := engine.Environments()
	if err != nil || len(items) != 1 { t.Fatalf("registry = %#v, %v", items, err) }
	if items[0].Metadata["type"] != "container" { t.Fatalf("metadata not preserved: %#v", items[0].Metadata) }
}

type fakeLifecycleProvider struct {
	fakeProvider
	performed provider.Action
}

func (p *fakeLifecycleProvider) Actions() []provider.Action {
	return []provider.Action{provider.ActionStart, provider.ActionStop}
}

func (p *fakeLifecycleProvider) Perform(_ context.Context, action provider.Action, _ string) error {
	p.performed = action
	return nil
}

func TestPerformRequiresRegisteredEnvironmentAndDispatchesAction(t *testing.T) {
	base := fakeProvider{id:"incus", items:[]provider.Environment{{ID:"dev-1", Name:"dev"}}}
	adapter := &fakeLifecycleProvider{fakeProvider:base}
	manager, err := provider.NewManager(adapter)
	if err != nil { t.Fatal(err) }
	store, err := registry.Open(t.TempDir()+"/registry.json")
	if err != nil { t.Fatal(err) }
	engine, err := New(manager, store)
	if err != nil { t.Fatal(err) }

	if _, err := engine.Perform(context.Background(), provider.ActionStart, "not-registered"); err == nil {
		t.Fatal("expected unregistered environment to be rejected")
	}
	if err := store.Add(registry.Environment{Name:"dev", Provider:"incus", Reference:"dev-1"}); err != nil {
		t.Fatal(err)
	}
	item, err := engine.Perform(context.Background(), provider.ActionStart, "dev")
	if err != nil { t.Fatal(err) }
	if item.Reference != "dev-1" || adapter.performed != provider.ActionStart {
		t.Fatalf("operation result = %#v, action = %q", item, adapter.performed)
	}
	if _, err := engine.Perform(context.Background(), provider.ActionReboot, "dev"); err == nil {
		t.Fatal("expected undeclared action to be rejected")
	}
}
