package schedule

import (
	"context"
	"log"
	"time"

	"pdf-design/internal/task"
)

// Runner executes one task trigger. Real render/delivery plug in later.
type Runner interface {
	Run(ctx context.Context, t task.Record) error
}

// StubRunner records intent only: log + success path for wiring the scheduler.
type StubRunner struct{}

func (StubRunner) Run(ctx context.Context, t task.Record) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	log.Printf("[schedule] run task id=%s name=%s template=%s cron=%s at=%s",
		t.ID, t.Name, t.TemplateID, t.CronExpr, time.Now().Format(time.RFC3339))
	return nil
}
