// Package home serves the LinuxVerse Home interface.
package home

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/Reaccionador2Jeje/LinuxVerse/internal/registry"
)

//go:embed web/*
var assets embed.FS

type Server struct {
	registry *registry.Store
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
	return &Server{registry: store}, nil
}

func (s *Server) Handler() http.Handler {
	webAssets, err := fs.Sub(assets, "web")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.health)
	mux.HandleFunc("/api/environments", s.environments)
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
