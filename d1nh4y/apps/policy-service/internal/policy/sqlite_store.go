package policy

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// SQLiteStore persists policies to a SQLite database file.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore initializes tables using the provided database connection.
func NewSQLiteStore(db *sql.DB) (*SQLiteStore, error) {
	store := &SQLiteStore{db: db}
	if err := store.initSchema(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *SQLiteStore) initSchema() error {
	const schema = `CREATE TABLE IF NOT EXISTS policies (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		description TEXT,
		version INTEGER NOT NULL,
		ir TEXT NOT NULL,
		tags TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);`

	_, err := s.db.Exec(schema)
	return err
}

// List returns all policies ordered by creation time descending.
func (s *SQLiteStore) List() ([]Policy, error) {
	const query = `SELECT id, name, description, version, ir, tags, created_at, updated_at
		FROM policies ORDER BY created_at DESC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var policies []Policy
	for rows.Next() {
		var (
			p        Policy
			irJSON   string
			tagsJSON sql.NullString
		)

		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Version, &irJSON, &tagsJSON, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}

		if err := json.Unmarshal([]byte(irJSON), &p.IR); err != nil {
			return nil, err
		}
		if p.IR == nil {
			p.IR = make(map[string]any)
		}

		if tagsJSON.Valid && tagsJSON.String != "" {
			if err := json.Unmarshal([]byte(tagsJSON.String), &p.Tags); err != nil {
				return nil, err
			}
		}
		if p.Tags == nil {
			p.Tags = make(map[string]string)
		}

		policies = append(policies, p)
	}

	return policies, rows.Err()
}

// Create inserts a new policy record.
func (s *SQLiteStore) Create(input Policy) (Policy, error) {
	now := time.Now().UTC()
	input.CreatedAt = now
	input.UpdatedAt = now

	if input.ID == "" {
		input.ID = generateID()
	}
	input.Version = 1
	if input.IR == nil {
		input.IR = make(map[string]any)
	}
	if input.Tags == nil {
		input.Tags = make(map[string]string)
	}

	irJSON, err := json.Marshal(input.IR)
	if err != nil {
		return Policy{}, err
	}

	tagsJSON, err := json.Marshal(input.Tags)
	if err != nil {
		return Policy{}, err
	}

	const insert = `INSERT INTO policies (id, name, description, version, ir, tags, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	_, err = s.db.Exec(insert, input.ID, input.Name, input.Description, input.Version, string(irJSON), string(tagsJSON), input.CreatedAt, input.UpdatedAt)
	if err != nil {
		return Policy{}, err
	}

	return input, nil
}

// Get retrieves a policy by ID.
func (s *SQLiteStore) Get(id string) (Policy, error) {
	const query = `SELECT id, name, description, version, ir, tags, created_at, updated_at FROM policies WHERE id = ?`

	var (
		p        Policy
		irJSON   string
		tagsJSON sql.NullString
	)

	if err := s.db.QueryRow(query, id).Scan(&p.ID, &p.Name, &p.Description, &p.Version, &irJSON, &tagsJSON, &p.CreatedAt, &p.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Policy{}, ErrNotFound
		}
		return Policy{}, err
	}

	if err := json.Unmarshal([]byte(irJSON), &p.IR); err != nil {
		return Policy{}, err
	}
	if p.IR == nil {
		p.IR = make(map[string]any)
	}

	if tagsJSON.Valid && tagsJSON.String != "" {
		if err := json.Unmarshal([]byte(tagsJSON.String), &p.Tags); err != nil {
			return Policy{}, err
		}
	}
	if p.Tags == nil {
		p.Tags = make(map[string]string)
	}

	return p, nil
}

// Delete removes a policy record by ID.
func (s *SQLiteStore) Delete(id string) error {
	const stmt = `DELETE FROM policies WHERE id = ?`
	result, err := s.db.Exec(stmt, id)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}
