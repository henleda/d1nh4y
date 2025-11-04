package simulator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	policy "github.com/example/d1nh4y/apps/policyservice/internal/policy"
)

// Result captures blast-radius metrics returned by the simulator service.
type Result struct {
	PolicyName        string   `json:"policy_name"`
	TotalEvents       int      `json:"total_events"`
	AffectedWorkloads []string `json:"affected_workloads"`
	BlockedEvents     int      `json:"blocked_events"`
}

// Client defines behavior for invoking the simulator.
type Client interface {
	Simulate(ctx context.Context, policy policy.Policy) (Result, error)
}

// HTTPClient implements Client by delegating to an HTTP API.
type HTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewHTTPClient constructs a simulator client.
func NewHTTPClient(baseURL string) *HTTPClient {
	trimmed := strings.TrimRight(baseURL, "/")
	return &HTTPClient{
		baseURL: trimmed,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type simulationRequest struct {
	Policy   map[string]any `json:"policy"`
	Metadata struct {
		ID          string            `json:"id,omitempty"`
		Name        string            `json:"name,omitempty"`
		Description string            `json:"description,omitempty"`
		Tags        map[string]string `json:"tags,omitempty"`
	} `json:"metadata"`
}

// Simulate posts the policy definition to the simulator service and returns the result.
func (c *HTTPClient) Simulate(ctx context.Context, p policy.Policy) (Result, error) {
	if c == nil {
		return Result{}, fmt.Errorf("nil simulator client")
	}

	if p.IR == nil {
		p.IR = make(map[string]any)
	}
	if p.Tags == nil {
		p.Tags = make(map[string]string)
	}

	body := simulationRequest{Policy: p.IR}
	body.Metadata.ID = p.ID
	body.Metadata.Name = p.Name
	body.Metadata.Description = p.Description
	body.Metadata.Tags = p.Tags

	payload, err := json.Marshal(body)
	if err != nil {
		return Result{}, fmt.Errorf("marshal simulation request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/simulate", bytes.NewReader(payload))
	if err != nil {
		return Result{}, fmt.Errorf("create simulation request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("invoke simulator: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("simulator returned status %d", resp.StatusCode)
	}

	var result Result
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Result{}, fmt.Errorf("decode simulator response: %w", err)
	}

	return result, nil
}
