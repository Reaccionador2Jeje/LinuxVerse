package home

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Reaccionador2Jeje/LinuxVerse/internal/core"
	"github.com/Reaccionador2Jeje/LinuxVerse/internal/provider"
	"github.com/Reaccionador2Jeje/LinuxVerse/internal/registry"
)

type homeTestProvider struct{}
func (homeTestProvider) Name() string { return "incus" }
func (homeTestProvider) Available(context.Context) error { return nil }
func (homeTestProvider) List(context.Context) ([]provider.Environment, error) {
	return []provider.Environment{{ID:"dev-01", Name:"Development", Status:"Running"}}, nil
}
func (p homeTestProvider) Inspect(ctx context.Context, id string) (provider.Environment, error) {
	items, _ := p.List(ctx)
	for _, item := range items { if item.ID == id { return item, nil } }
	return provider.Environment{}, nil
}

func TestHomeServesDashboardAndEnvironmentAPI(t *testing.T) {
	store, err := registry.Open(filepath.Join(t.TempDir(), "registry.json"))
	if err != nil { t.Fatal(err) }
	manager, err := provider.NewManager(homeTestProvider{})
	if err != nil { t.Fatal(err) }
	engine, err := core.New(manager, store)
	if err != nil { t.Fatal(err) }
	server := &Server{registry: store, core: engine}
	handler := server.Handler()

	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "LinuxVerse Home") {
		t.Fatalf("dashboard response = %d, expected the Home page", page.Code)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/environments", strings.NewReader("{\"name\":\"My workspace\",\"provider\":\"incus\",\"reference\":\"manual-01\"}"))
	request.Header.Set("Content-Type", "application/json")
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, request)
	if created.Code != http.StatusCreated { t.Fatalf("create response = %d, body: %s", created.Code, created.Body.String()) }

	list := httptest.NewRecorder()
	handler.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/environments", nil))
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), "My workspace") {
		t.Fatalf("list response = %d, body: %s", list.Code, list.Body.String())
	}

	providers := httptest.NewRecorder()
	handler.ServeHTTP(providers, httptest.NewRequest(http.MethodGet, "/api/providers", nil))
	if providers.Code != http.StatusOK || !strings.Contains(providers.Body.String(), "\"incus\"") {
		t.Fatalf("providers response = %d, body: %s", providers.Code, providers.Body.String())
	}

	discovery := httptest.NewRecorder()
	handler.ServeHTTP(discovery, httptest.NewRequest(http.MethodGet, "/api/discover?provider=incus", nil))
	if discovery.Code != http.StatusOK || !strings.Contains(discovery.Body.String(), "Development") {
		t.Fatalf("discovery response = %d, body: %s", discovery.Code, discovery.Body.String())
	}

	syncRequest := httptest.NewRequest(http.MethodPost, "/api/environments/sync", strings.NewReader("{\"provider\":\"incus\"}"))
	syncRequest.Header.Set("Content-Type", "application/json")
	synced := httptest.NewRecorder()
	handler.ServeHTTP(synced, syncRequest)
	if synced.Code != http.StatusOK || !strings.Contains(synced.Body.String(), "\"imported\":1") {
		t.Fatalf("sync response = %d, body: %s", synced.Code, synced.Body.String())
	}
}

func TestHomeRejectsNonLoopbackBinding(t *testing.T) {
	err := ListenAndServe("0.0.0.0:8787")
	if err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("expected loopback binding error, got %v", err)
	}
}
