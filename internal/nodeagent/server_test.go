package nodeagent

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNodeEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1/node", nil)
	res := httptest.NewRecorder()
	NewHandler("").ServeHTTP(res, req)
	if res.Code != http.StatusOK { t.Fatalf("status = %d, want 200", res.Code) }
	if res.Header().Get("Content-Type") == "" { t.Fatal("missing content type") }
}

func TestBearerTokenRequired(t *testing.T) {
	handler := NewHandler("secret")
	req := httptest.NewRequest(http.MethodGet, "/v1/node", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusUnauthorized { t.Fatalf("status = %d, want 401", res.Code) }
	req = httptest.NewRequest(http.MethodGet, "/v1/node", nil)
	req.Header.Set("Authorization", "Bearer secret")
	res = httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK { t.Fatalf("authenticated status = %d, want 200", res.Code) }
}

func TestLoopbackAddress(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:8789", "localhost:8789", "[::1]:8789"} {
		if !IsLoopbackAddress(addr) { t.Errorf("%s should be loopback", addr) }
	}
	if IsLoopbackAddress("0.0.0.0:8789") { t.Fatal("wildcard bind must not be loopback") }
}
