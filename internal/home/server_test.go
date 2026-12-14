package home

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Reaccionador2Jeje/LinuxVerse/internal/registry"
)

func TestHomeServesDashboardAndEnvironmentAPI(t *testing.T) {
	store, err := registry.Open(filepath.Join(t.TempDir(), "registry.json"))
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{registry: store}
	handler := server.Handler()

	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "LinuxVerse Home") {
		t.Fatalf("dashboard response = %d, expected the Home page", page.Code)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/environments", strings.NewReader("{\"name\":\"My workspace\",\"provider\":\"incus\",\"reference\":\"dev-01\"}"))
	request.Header.Set("Content-Type", "application/json")
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, request)
	if created.Code != http.StatusCreated {
		t.Fatalf("create response = %d, body: %s", created.Code, created.Body.String())
	}

	list := httptest.NewRecorder()
	handler.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/environments", nil))
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), "My workspace") {
		t.Fatalf("list response = %d, body: %s", list.Code, list.Body.String())
	}
}
