package cron

import (
	"context"
	"sync"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

// Job represents a scheduled job.
type Job struct {
	Name     string
	Schedule string // cron expression (e.g., "*/10 * * * * *" for every 10 seconds)
	Handler  func(ctx context.Context) error
}

// Scheduler manages scheduled jobs.
type Scheduler struct {
	cron   *cron.Cron
	logger *zap.Logger
	jobs   []Job
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewScheduler creates a new cron scheduler.
func NewScheduler(logger *zap.Logger) *Scheduler {
	// Create cron with seconds field support
	c := cron.New(cron.WithSeconds())

	ctx, cancel := context.WithCancel(context.Background())

	return &Scheduler{
		cron:   c,
		logger: logger,
		jobs:   make([]Job, 0),
		ctx:    ctx,
		cancel: cancel,
	}
}

// Register adds a job to the scheduler.
func (s *Scheduler) Register(job Job) error {
	s.jobs = append(s.jobs, job)

	_, err := s.cron.AddFunc(job.Schedule, func() {
		s.wg.Add(1)
		defer s.wg.Done()

		// Check if context is cancelled
		select {
		case <-s.ctx.Done():
			return
		default:
		}

		s.logger.Debug("running cron job", zap.String("name", job.Name))

		if err := job.Handler(s.ctx); err != nil {
			s.logger.Error("cron job failed",
				zap.String("name", job.Name),
				zap.Error(err),
			)
		}
	})
	if err != nil {
		return err
	}

	s.logger.Info("registered cron job",
		zap.String("name", job.Name),
		zap.String("schedule", job.Schedule),
	)

	return nil
}

// Start begins running the scheduler.
func (s *Scheduler) Start() {
	s.logger.Info("starting cron scheduler",
		zap.Int("jobs", len(s.jobs)),
	)
	s.cron.Start()
}

// Stop gracefully stops the scheduler.
func (s *Scheduler) Stop() {
	s.logger.Info("stopping cron scheduler")

	// Cancel context to signal jobs to stop
	s.cancel()

	// Stop accepting new jobs
	ctx := s.cron.Stop()

	// Wait for running jobs to complete
	<-ctx.Done()
	s.wg.Wait()

	s.logger.Info("cron scheduler stopped")
}

// Jobs returns the list of registered jobs.
func (s *Scheduler) Jobs() []Job {
	return s.jobs
}
