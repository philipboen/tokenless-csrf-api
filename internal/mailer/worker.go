package mailer

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"
)

type Worker struct {
	queue             chan Job
	mailer            Client
	maxRetries        int
	perAttemptTimeout time.Duration
	wg                sync.WaitGroup
	logger            *zap.SugaredLogger
}

func NewWorker(bufferSize, workerCount, maxRetries int, perAttemptTimeout time.Duration, mailer Client, logger *zap.SugaredLogger) *Worker {
	w := &Worker{
		queue:             make(chan Job, bufferSize),
		mailer:            mailer,
		maxRetries:        maxRetries,
		perAttemptTimeout: perAttemptTimeout,
		logger:            logger,
	}

	for range workerCount {
		w.wg.Add(1)
		go func() {
			defer w.wg.Done()
			for job := range w.queue {
				w.handle(job)
			}
		}()
	}

	return w
}

// Enqueue submits a job to the pool. If the buffer is full it falls back
// to a detached goroutine so callers are never blocked.
func (w *Worker) Enqueue(job Job) {
	select {
	case w.queue <- job:
	default:
		w.logger.Warnw("mail queue full, running job outside pool", "to", job.To)
		w.wg.Go(func() {
			w.handle(job)
		})
	}
}

// Shutdown closes the job queue and blocks until every in-flight job finishes.
func (w *Worker) Shutdown() {
	close(w.queue)
	w.wg.Wait()
}

func (w *Worker) handle(job Job) {
	var lastErr error

	for attempt := range w.maxRetries {
		ctx, cancel := context.WithTimeout(context.Background(), w.perAttemptTimeout)
		lastErr = job.Send(ctx, w.mailer)
		cancel()

		if lastErr == nil {
			return
		}

		w.logger.Warnw("email send failed",
			"to", job.To,
			"attempt", attempt+1,
			"of", w.maxRetries,
			"error", lastErr,
		)

		// No sleep after the final attempt.
		if attempt < w.maxRetries-1 {
			time.Sleep(time.Duration(attempt+1) * time.Second)
		}
	}

	w.logger.Errorw("email permanently failed after all retries",
		"to", job.To,
		"error", lastErr,
	)
}
