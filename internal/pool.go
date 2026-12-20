package internal

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
)

var ErrConcurrencyNotPositive = errors.New("concurrency must be positive number")

type WorkerPool struct {
	workers []*Worker
	wg      sync.WaitGroup
}

func NewWorkerPool(
	queue *Queue,
	registry *Registry,
	concurrency int,
) (*WorkerPool, error) {
	if queue == nil {
		return nil, ErrQueueCantBeNil
	}
	if registry == nil {
		return nil, ErrRegistryCantBeNil
	}
	if concurrency < 1 {
		return nil, ErrConcurrencyNotPositive
	}

	workers := make([]*Worker, 0, concurrency)

	for i := range concurrency {
		worker, err := NewWorker(i, queue, registry)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize worker %d: %w", i, err)
		}
		workers = append(workers, worker)
	}

	pool := &WorkerPool{workers: workers}
	return pool, nil
}

func (p *WorkerPool) Start(ctx context.Context) {
	for _, worker := range p.workers {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()

			err := worker.Run(ctx)
			if errors.Is(err, context.Canceled) ||
				errors.Is(err, context.DeadlineExceeded) {
				return
			}
			if err != nil {
				slog.Error(
					"worker failed",
					"worker_id", worker.id,
					"error", err,
				)
			}
		}()
	}
}

func (p *WorkerPool) Wait() {
	p.wg.Wait()
}
