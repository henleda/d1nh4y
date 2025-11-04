package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	evidence "github.com/example/d1nh4y/apps/policyservice/internal/evidence"
	policy "github.com/example/d1nh4y/apps/policyservice/internal/policy"
	recipes "github.com/example/d1nh4y/apps/policyservice/internal/recipes"
	sim "github.com/example/d1nh4y/apps/policyservice/internal/simulator"
)

// Server exposes HTTP handlers for policy CRUD operations and health checks.
type Server struct {
	store     policy.Store
	evidence  evidence.Store
	simulator sim.Client
}

// NewServer constructs a new API server backed by the provided store.
func NewServer(store policy.Store, evidence evidence.Store, simulator sim.Client) *Server {
	return &Server{store: store, evidence: evidence, simulator: simulator}
}

// Router returns the HTTP handler for the API server.
func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/policies", s.handlePolicies)
	mux.HandleFunc("/policies/", s.handlePolicy)
	mux.HandleFunc("/evidence", s.handleEvidence)
	mux.HandleFunc("/recipes", s.handleRecipes)
	mux.HandleFunc("/recipes/", s.handleRecipeAction)
	mux.HandleFunc("/simulations", s.handleSimulation)
	return loggingMiddleware(corsMiddleware(mux))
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

func (s *Server) handlePolicy(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/policies/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		s.handleGetPolicy(w, r, id)
	case http.MethodDelete:
		s.handleDeletePolicy(w, r, id)
	default:
		w.Header().Set("Allow", "GET, DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type simulatePolicyRequest struct {
	PolicyID string         `json:"policy_id"`
	Policy   *policy.Policy `json:"policy"`
}

type simulatePolicyResponse struct {
	PolicyID          string   `json:"policy_id,omitempty"`
	PolicyName        string   `json:"policy_name"`
	TotalEvents       int      `json:"total_events"`
	AffectedWorkloads []string `json:"affected_workloads"`
	BlockedEvents     int      `json:"blocked_events"`
}

func (s *Server) handleSimulation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if s.simulator == nil {
		http.Error(w, "simulation service unavailable", http.StatusServiceUnavailable)
		return
	}

	defer r.Body.Close()
	var req simulatePolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		return
	}

	var target policy.Policy
	var err error
	if req.PolicyID != "" {
		target, err = s.store.Get(req.PolicyID)
		if err != nil {
			if errors.Is(err, policy.ErrNotFound) {
				http.Error(w, "policy not found", http.StatusNotFound)
				return
			}
			http.Error(w, "failed to load policy", http.StatusInternalServerError)
			return
		}
	} else if req.Policy != nil {
		target = *req.Policy
		if target.IR == nil {
			target.IR = map[string]any{}
		}
		if target.Tags == nil {
			target.Tags = map[string]string{}
		}
	} else {
		http.Error(w, "policy_id or policy is required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	result, err := s.simulator.Simulate(ctx, target)
	if err != nil {
		log.Printf("simulate policy error: %v", err)
		http.Error(w, "failed to simulate policy", http.StatusBadGateway)
		return
	}

	if s.evidence != nil {
		details := map[string]any{
			"total_events":       result.TotalEvents,
			"blocked_events":     result.BlockedEvents,
			"affected_workloads": result.AffectedWorkloads,
		}
		entry := evidence.Entry{
			PolicyID: target.ID,
			Type:     "simulation_run",
			Summary:  "Simulation executed",
			Details:  details,
		}
		if err := s.evidence.Record(r.Context(), entry); err != nil {
			log.Printf("failed to record simulation evidence: %v", err)
		}
	}

	response := simulatePolicyResponse{
		PolicyID:          req.PolicyID,
		PolicyName:        result.PolicyName,
		TotalEvents:       result.TotalEvents,
		AffectedWorkloads: result.AffectedWorkloads,
		BlockedEvents:     result.BlockedEvents,
	}

	respondJSON(w, http.StatusOK, response)
}

func (s *Server) handleEvidence(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if s.evidence == nil {
		http.Error(w, "evidence store unavailable", http.StatusServiceUnavailable)
		return
	}

	entries, err := s.evidence.List(r.Context(), 100)
	if err != nil {
		log.Printf("failed to list evidence: %v", err)
		http.Error(w, "failed to list evidence", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, entries)
}

func (s *Server) handleRecipes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	respondJSON(w, http.StatusOK, recipes.List())
}

func (s *Server) handleRecipeAction(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/recipes/")
	parts := strings.Split(trimmed, "/")
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, r)
		return
	}

	recipeID := parts[0]
	recipe, ok := recipes.Find(recipeID)
	if !ok {
		http.NotFound(w, r)
		return
	}

	if len(parts) == 1 {
		s.handleRecipeDetails(w, r, recipe)
		return
	}

	action := parts[1]
	switch action {
	case "apply":
		s.handleApplyRecipe(w, r, recipe)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) handleRecipeDetails(w http.ResponseWriter, r *http.Request, recipe recipes.Recipe) {
	switch r.Method {
	case http.MethodGet:
		respondJSON(w, http.StatusOK, recipe)
	default:
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleApplyRecipe(w http.ResponseWriter, r *http.Request, recipe recipes.Recipe) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	policyInput := policy.Policy{
		Name:        recipe.Name,
		Description: recipe.Description,
		IR:          recipe.IR,
		Tags:        recipe.Tags,
	}

	created, err := s.store.Create(policyInput)
	if err != nil {
		http.Error(w, "failed to apply recipe", http.StatusInternalServerError)
		return
	}

	if s.evidence != nil {
		details := map[string]any{
			"recipe_id":  recipe.ID,
			"category":   recipe.Category,
			"risk_level": recipe.RiskLevel,
			"source":     "recipe_marketplace",
		}
		entry := evidence.Entry{
			PolicyID: created.ID,
			Type:     "policy_created",
			Summary:  "Policy created from recipe",
			Details:  details,
		}
		if err := s.evidence.Record(r.Context(), entry); err != nil {
			log.Printf("failed to record recipe evidence: %v", err)
		}
	}

	respondJSON(w, http.StatusCreated, created)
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

	if err := validateCreateRequest(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.IR == nil {
		req.IR = map[string]any{}
	}
	if req.Tags == nil {
		req.Tags = map[string]string{}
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

	if s.evidence != nil {
		details := map[string]any{
			"name": created.Name,
			"tags": created.Tags,
		}
		entry := evidence.Entry{
			PolicyID: created.ID,
			Type:     "policy_created",
			Summary:  "Policy published",
			Details:  details,
		}
		if err := s.evidence.Record(r.Context(), entry); err != nil {
			log.Printf("failed to record policy evidence: %v", err)
		}
	}

	respondJSON(w, http.StatusCreated, created)
}

func (s *Server) handleGetPolicy(w http.ResponseWriter, r *http.Request, id string) {
	record, err := s.store.Get(id)
	if err != nil {
		if errors.Is(err, policy.ErrNotFound) {
			http.Error(w, "policy not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to load policy", http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, record)
}

func (s *Server) handleDeletePolicy(w http.ResponseWriter, r *http.Request, id string) {
	if err := s.store.Delete(id); err != nil {
		if errors.Is(err, policy.ErrNotFound) {
			http.Error(w, "policy not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to delete policy", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validateCreateRequest(req createPolicyRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return errors.New("name is required")
	}
	return nil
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

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
