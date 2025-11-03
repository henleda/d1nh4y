package api

import (
	"encoding/json"
	"log"
	"net/http"

	policy "github.com/example/d1nh4y/apps/policyservice/internal/policy"
)

// Server exposes HTTP handlers for policy CRUD operations and health checks.
type Server struct {
	store policy.Store
}

// NewServer constructs a new API server backed by the provided store.
func NewServer(store policy.Store) *Server {
	return &Server{store: store}
}

// Router returns the HTTP handler for the API server.
func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/policies", s.handlePolicies)
	return loggingMiddleware(mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handlePolicies(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleListPolicies(w, r)
	case http.MethodPost:
		s.handleCreatePolicy(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleListPolicies(w http.ResponseWriter, r *http.Request) {
	policies, err := s.store.List()
	if err != nil {
		http.Error(w, "failed to list policies", http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, policies)
}

type createPolicyRequest struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	IR          map[string]any    `json:"ir"`
	Tags        map[string]string `json:"tags"`
}

func (s *Server) handleCreatePolicy(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var req createPolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		return
	}

	policyInput := policy.Policy{
		Name:        req.Name,
		Description: req.Description,
		IR:          req.IR,
		Tags:        req.Tags,
	}

	created, err := s.store.Create(policyInput)
	if err != nil {
		http.Error(w, "failed to create policy", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusCreated, created)
}

func respondJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("failed to encode JSON response: %v", err)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

