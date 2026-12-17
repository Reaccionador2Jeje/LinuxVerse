// Package home serves the LinuxVerse Home interface.
package home

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/Reaccionador2Jeje/LinuxVerse/internal/core"
	"github.com/Reaccionador2Jeje/LinuxVerse/internal/provider"
	"github.com/Reaccionador2Jeje/LinuxVerse/internal/registry"
)

//go:embed web/*
var assets embed.FS

type Server struct {
	registry *registry.Store
	core     *core.Engine
}

func New() (*Server, error) {
	path, err := registry.DefaultPath()
	if err != nil {
		return nil, err
	}
	store, err := registry.Open(path)
	if err != nil {
		return nil, err
	}
	manager, err := provider.NewManager(provider.Incus{}, provider.OpenNebula{})
	if err != nil {
		return nil, err
	}
	engine, err := core.New(manager, store)
	if err != nil {
		return nil, err
	}
	return &Server{registry: store, core: engine}, nil
}

func (s *Server) Handler() http.Handler {
	webAssets, err := fs.Sub(assets, "web")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.health)
	mux.HandleFunc("/api/environments", s.environments)
	mux.HandleFunc("/api/providers", s.providers)
	mux.HandleFunc("/api/discover", s.discover)
	mux.HandleFunc("/api/environments/sync", s.syncEnvironments)
	mux.HandleFunc("/api/environments/action", s.environmentAction)
	fileServer := http.FileServer(http.FS(webAssets))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			data, err := assets.ReadFile("web/index.html")
			if err != nil {
				http.Error(w, "Home interface is unavailable", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(data)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
	return securityHeaders(mux)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "product": "LinuxVerse Home"})
}

func (s *Server) providers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.core == nil {
		http.Error(w, "provider manager unavailable", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	writeJSON(w, http.StatusOK, s.core.ProviderStatus(ctx))
}

func (s *Server) discover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.core == nil {
		http.Error(w, "provider manager unavailable", http.StatusServiceUnavailable)
		return
	}
	providerID := strings.TrimSpace(r.URL.Query().Get("provider"))
	if providerID == "" {
		http.Error(w, "provider query parameter is required", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	items, err := s.core.Discover(ctx, providerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"provider": providerID, "environments": items})
}

func (s *Server) syncEnvironments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.core == nil {
		http.Error(w, "provider manager unavailable", http.StatusServiceUnavailable)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4*1024)
	var input struct {
		Provider string `json:"provider"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON request", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(input.Provider) == "" {
		http.Error(w, "provider is required", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	result, err := s.core.Sync(ctx, input.Provider)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) environmentAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.core == nil {
		http.Error(w, "provider manager unavailable", http.StatusServiceUnavailable)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4*1024)
	var input struct {
		Environment string         `json:"environment"`
		Action      provider.Action `json:"action"`
		Confirm     bool           `json:"confirm"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON request", http.StatusBadRequest)
		return
	}
	switch input.Action {
	case provider.ActionStart, provider.ActionStop, provider.ActionRestart,
		provider.ActionResume, provider.ActionShutdown, provider.ActionReboot:
	default:
		http.Error(w, "unsupported lifecycle action", http.StatusBadRequest)
		return
	}
	switch input.Action {
	case provider.ActionStop, provider.ActionRestart, provider.ActionShutdown, provider.ActionReboot:
		if !input.Confirm {
			http.Error(w, "this operation may interrupt workloads; explicit confirmation is required", http.StatusBadRequest)
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	item, err := s.core.Perform(ctx, input.Action, input.Environment)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "accepted", "environment": item.Name, "provider": item.Provider,
		"reference": item.Reference, "action": input.Action,
	})
}

func (s *Server) environments(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := s.registry.List()
		if err != nil {
			http.Error(w, "could not read environment registry", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, items)
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
		var input struct {
			Name      string `json:"name"`
			Provider  string `json:"provider"`
			Reference string `json:"reference"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid JSON request", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Provider) == "" || strings.TrimSpace(input.Reference) == "" {
			http.Error(w, "name, provider and reference are required", http.StatusBadRequest)
			return
		}
		if err := s.registry.Add(registry.Environment{
			Name: input.Name, Provider: input.Provider, Reference: input.Reference,
		}); err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, registry.ErrAlreadyExists) {
				status = http.StatusConflict
			}
			if status == http.StatusConflict {
				http.Error(w, err.Error(), status)
			} else {
				http.Error(w, "could not save environment", status)
			}
			return
		}
		items, err := s.registry.List()
		if err != nil {
			http.Error(w, "environment saved but registry could not be reloaded", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, items)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func ListenAndServe(addr string) error {
	if strings.TrimSpace(addr) == "" {
		return fmt.Errorf("listen address cannot be empty")
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid listen address %q: %w", addr, err)
	}
	ip := net.ParseIP(host)
	if !strings.EqualFold(host, "localhost") && (ip == nil || !ip.IsLoopback()) {
		return fmt.Errorf("LinuxVerse Home only accepts loopback addresses; use 127.0.0.1:8787 or localhost:8787")
	}
	server, err := New()
	if err != nil {
		return err
	}
	httpServer := &http.Server{
		Addr: addr, Handler: server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	return httpServer.ListenAndServe()
}
