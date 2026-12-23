package schedule

import (
	"context"
	"log"
	"sync"

	"github.com/robfig/cron/v3"

	"pdf-design/internal/task"
)

// Scheduler loads enabled tasks from MySQL and fires Runner on cron.
type Scheduler struct {
	Store  *task.Store
	Runner Runner

	mu   sync.Mutex
	cron *cron.Cron
}

func New(store *task.Store, runner Runner) *Scheduler {
	if runner == nil {
		runner = StubRunner{}
	}
	return &Scheduler{Store: store, Runner: runner}
}

// Start builds a cron from DB and runs until ctx is cancelled.
func (s *Scheduler) Start(ctx context.Context) error {
	if err := s.Reload(ctx); err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		s.mu.Lock()
		c := s.cron
		s.cron = nil
		s.mu.Unlock()
		if c != nil {
			<-c.Stop().Done()
		}
	}()
	return nil
}

// Reload replaces cron entries from enabled tasks in MySQL.
func (s *Scheduler) Reload(ctx context.Context) error {
	list, err := s.Store.ListEnabled(ctx)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cron != nil {
		<-s.cron.Stop().Done()
	}
	c := cron.New()
	n := 0
	for _, t := range list {
		rec := t
		if rec.CronExpr == "" {
			log.Printf("[schedule] skip %s: empty cron", rec.ID)
			continue
		}
		id, err := c.AddFunc(rec.CronExpr, func() {
			s.fire(rec)
		})
		if err != nil {
			log.Printf("[schedule] register %s cron=%q: %v", rec.ID, rec.CronExpr, err)
			continue
		}
		n++
		log.Printf("[schedule] registered id=%s entry=%d cron=%s", rec.ID, id, rec.CronExpr)
	}
	c.Start()
	s.cron = c
	log.Printf("[schedule] loaded %d enabled task(s)", n)
	return nil
}

func (s *Scheduler) fire(rec task.Record) {
	ctx := context.Background()
	runID, err := s.Store.StartRun(ctx, rec.ID)
	if err != nil {
		log.Printf("[schedule] StartRun %s: %v", rec.ID, err)
		return
	}
	runErr := s.Runner.Run(ctx, rec)
	if ferr := s.Store.FinishRun(ctx, runID, runErr); ferr != nil {
		log.Printf("[schedule] FinishRun %s: %v", rec.ID, ferr)
	}
}
