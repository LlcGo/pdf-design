package task

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

type Record struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	TemplateID   string          `json:"templateId"`
	DataSourceID *string         `json:"dataSourceId,omitempty"`
	Delivery     json.RawMessage `json:"delivery"`
	CronExpr     string          `json:"cronExpr"`
	Enabled      bool            `json:"enabled"`
	UpdatedAt    time.Time       `json:"updatedAt"`
}

type Store struct {
	DB *sql.DB
}

func (s *Store) List(ctx context.Context) ([]Record, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, name, template_id, data_source_id, delivery_json, cron_expr, enabled, updated_at
		FROM tasks ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		r, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) Get(ctx context.Context, id string) (*Record, error) {
	row := s.DB.QueryRowContext(ctx, `
		SELECT id, name, template_id, data_source_id, delivery_json, cron_expr, enabled, updated_at
		FROM tasks WHERE id = ?`, id)
	r, err := scan(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) ListEnabled(ctx context.Context) ([]Record, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, name, template_id, data_source_id, delivery_json, cron_expr, enabled, updated_at
		FROM tasks WHERE enabled = 1 AND cron_expr <> '' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		r, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) Delete(ctx context.Context, id string) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM tasks WHERE id = ?`, id)
	return err
}

func (s *Store) StartRun(ctx context.Context, taskID string) (int64, error) {
	res, err := s.DB.ExecContext(ctx, `
		INSERT INTO task_runs (task_id, status) VALUES (?, 'running')`, taskID)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) FinishRun(ctx context.Context, runID int64, runErr error) error {
	status := "success"
	var msg any
	if runErr != nil {
		status = "failed"
		msg = runErr.Error()
	}
	_, err := s.DB.ExecContext(ctx, `
		UPDATE task_runs SET status = ?, error_message = ?, finished_at = CURRENT_TIMESTAMP(3)
		WHERE id = ?`, status, msg, runID)
	return err
}

func (s *Store) Upsert(ctx context.Context, r Record) error {
	if r.ID == "" || r.Name == "" || r.TemplateID == "" {
		return fmt.Errorf("id, name, templateId are required")
	}
	if len(r.Delivery) == 0 {
		r.Delivery = json.RawMessage(`{}`)
	}
	enabled := 0
	if r.Enabled {
		enabled = 1
	}
	var ds any
	if r.DataSourceID != nil && *r.DataSourceID != "" {
		ds = *r.DataSourceID
	}
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO tasks (id, name, template_id, data_source_id, delivery_json, cron_expr, enabled)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			name = VALUES(name),
			template_id = VALUES(template_id),
			data_source_id = VALUES(data_source_id),
			delivery_json = VALUES(delivery_json),
			cron_expr = VALUES(cron_expr),
			enabled = VALUES(enabled)`,
		r.ID, r.Name, r.TemplateID, ds, []byte(r.Delivery), r.CronExpr, enabled)
	return err
}

type scanner interface {
	Scan(dest ...any) error
}

func scan(row scanner) (Record, error) {
	var r Record
	var ds sql.NullString
	var enabled int
	err := row.Scan(&r.ID, &r.Name, &r.TemplateID, &ds, &r.Delivery, &r.CronExpr, &enabled, &r.UpdatedAt)
	if err != nil {
		return r, err
	}
	if ds.Valid {
		r.DataSourceID = &ds.String
	}
	r.Enabled = enabled == 1
	return r, nil
}
