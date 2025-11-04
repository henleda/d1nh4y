package evidence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	policy "github.com/example/d1nh4y/apps/policyservice/internal/policy"
)

// Entry represents an item of compliance evidence (policy lifecycle or simulation run).
type Entry struct {
	ID        string         `json:"id"`
	PolicyID  string         `json:"policy_id,omitempty"`
	Type      string         `json:"type"`
	Summary   string         `json:"summary"`
	Details   map[string]any `json:"details,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

// Store provides methods for recording and retrieving evidence entries.
type Store interface {
	Record(ctx context.Context, entry Entry) error
	List(ctx context.Context, limit int) ([]Entry, error)
}

// SQLiteStore persists evidence entries in a SQLite table.
type SQLiteStore struct {
	db *sql.DB
}

const createEvidenceTable = `
CREATE TABLE IF NOT EXISTS evidence (
	id TEXT PRIMARY KEY,
	policy_id TEXT,
	type TEXT NOT NULL,
	summary TEXT NOT NULL,
	details TEXT,
	created_at DATETIME NOT NULL
);
`

// NewSQLiteStore initializes the evidence table using the provided database handle.
func NewSQLiteStore(db *sql.DB) (*SQLiteStore, error) {
	if db == nil {
		return nil, fmt.Errorf("nil database handle")
	}
	if _, err := db.Exec(createEvidenceTable); err != nil {
		return nil, fmt.Errorf("create evidence table: %w", err)
	}
	return &SQLiteStore{db: db}, nil
}

// Record inserts a new evidence entry.
func (s *SQLiteStore) Record(ctx context.Context, entry Entry) error {
	if entry.ID == "" {
		entry.ID = policy.GenerateID()
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}

	var detailsJSON []byte
	var err error
	if len(entry.Details) > 0 {
		detailsJSON, err = json.Marshal(entry.Details)
		if err != nil {
			return fmt.Errorf("marshal evidence details: %w", err)
		}
	}

	const insert = `INSERT INTO evidence (id, policy_id, type, summary, details, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`

	if _, err := s.db.ExecContext(ctx, insert, entry.ID, entry.PolicyID, entry.Type, entry.Summary, string(detailsJSON), entry.CreatedAt); err != nil {
		return fmt.Errorf("insert evidence: %w", err)
	}
	return nil
}

// List returns the most recent evidence entries ordered by creation time descending.
func (s *SQLiteStore) List(ctx context.Context, limit int) ([]Entry, error) {
	if limit <= 0 {
		limit = 50
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, policy_id, type, summary, details, created_at
		FROM evidence
		ORDER BY created_at DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("query evidence: %w", err)
	}
	defer rows.Close()

	entries := make([]Entry, 0, limit)
	for rows.Next() {
		var (
			e       Entry
			details sql.NullString
		)
		if err := rows.Scan(&e.ID, &e.PolicyID, &e.Type, &e.Summary, &details, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan evidence: %w", err)
		}
		if details.Valid && details.String != "" {
			if err := json.Unmarshal([]byte(details.String), &e.Details); err != nil {
				return nil, fmt.Errorf("unmarshal evidence details: %w", err)
			}
		} else {
			e.Details = map[string]any{}
		}
		entries = append(entries, e)
	}

	return entries, rows.Err()
}
