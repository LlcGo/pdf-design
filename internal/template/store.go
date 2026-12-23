package template

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

type Record struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	PageSize    string          `json:"pageSize"`
	Orientation string          `json:"orientation"`
	Body        json.RawMessage `json:"body"`
	UpdatedAt   time.Time       `json:"updatedAt"`
}

type Store struct {
	DB *sql.DB
}

func (s *Store) List(ctx context.Context) ([]Record, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, name, page_size, orientation, body_json, updated_at
		FROM templates ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		var r Record
		if err := rows.Scan(&r.ID, &r.Name, &r.PageSize, &r.Orientation, &r.Body, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) Get(ctx context.Context, id string) (*Record, error) {
	var r Record
	err := s.DB.QueryRowContext(ctx, `
		SELECT id, name, page_size, orientation, body_json, updated_at
		FROM templates WHERE id = ?`, id).
		Scan(&r.ID, &r.Name, &r.PageSize, &r.Orientation, &r.Body, &r.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) Upsert(ctx context.Context, r Record) error {
	if r.ID == "" || r.Name == "" {
		return fmt.Errorf("id and name are required")
	}
	if r.PageSize == "" {
		r.PageSize = "A4"
	}
	if r.Orientation == "" {
		r.Orientation = "portrait"
	}
	if len(r.Body) == 0 {
		r.Body = json.RawMessage(`{"pages":[{"components":[]}]}`)
	}
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO templates (id, name, page_size, orientation, body_json)
		VALUES (?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			name = VALUES(name),
			page_size = VALUES(page_size),
			orientation = VALUES(orientation),
			body_json = VALUES(body_json)`,
		r.ID, r.Name, r.PageSize, r.Orientation, []byte(r.Body))
	return err
}
