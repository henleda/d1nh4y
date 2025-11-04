package recipes

import "time"

// Recipe represents a curated policy template ready for import.
type Recipe struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	Category     string            `json:"category"`
	RiskLevel    string            `json:"risk_level"`
	LastReviewed time.Time         `json:"last_reviewed"`
	Tags         map[string]string `json:"tags"`
	IR           map[string]any    `json:"ir"`
}

var catalog = []Recipe{
	{
		ID:           "restrict-sensitive-syscalls",
		Name:         "Restrict Sensitive Syscalls",
		Description:  "Block PCI workloads from invoking file access syscalls outside approved paths.",
		Category:     "Workload Hardening",
		RiskLevel:    "medium",
		LastReviewed: time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
		Tags: map[string]string{
			"framework": "SOX",
			"owner":     "secops",
		},
		IR: map[string]any{
			"name": "restrict-sensitive-syscalls",
			"selectors": []map[string]any{
				{"labels": []string{"pci"}, "syscall": "open"},
			},
			"actions": []map[string]any{
				{"type": "block"},
			},
		},
	},
	{
		ID:           "monitor-admin-shell",
		Name:         "Monitor Admin Shell Access",
		Description:  "Audit shell executions by privileged service accounts to provide traceability.",
		Category:     "Visibility",
		RiskLevel:    "low",
		LastReviewed: time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC),
		Tags: map[string]string{
			"framework": "ISO27001",
			"owner":     "compliance",
		},
		IR: map[string]any{
			"name": "monitor-admin-shell",
			"selectors": []map[string]any{
				{"labels": []string{"prod"}, "syscall": "execve"},
			},
			"actions": []map[string]any{
				{"type": "audit"},
			},
		},
	},
	{
		ID:           "enforce-network-egress",
		Name:         "Enforce Sensitive Egress Control",
		Description:  "Block outbound connections from finance workloads unless explicitly allowed.",
		Category:     "Network Controls",
		RiskLevel:    "high",
		LastReviewed: time.Date(2025, 5, 20, 0, 0, 0, 0, time.UTC),
		Tags: map[string]string{
			"framework": "PCI",
			"owner":     "network",
		},
		IR: map[string]any{
			"name": "enforce-network-egress",
			"selectors": []map[string]any{
				{"labels": []string{"finance"}, "syscall": "connect"},
			},
			"actions": []map[string]any{
				{"type": "block"},
			},
		},
	},
}

// List returns all curated recipes.
func List() []Recipe {
	return catalog
}

// Find returns a recipe by ID.
func Find(id string) (Recipe, bool) {
	for _, recipe := range catalog {
		if recipe.ID == id {
			return recipe, true
		}
	}
	return Recipe{}, false
}
