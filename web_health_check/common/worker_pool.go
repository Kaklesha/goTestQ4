package common

import "log/slog"

type WorkerPool[T any] struct {
	jobs chan T
}

type job[T any] func(data T)

func NewWorkerPool[T any](workers int, workerHandler job[T]) *WorkerPool[T] {
	wp := &WorkerPool[T]{
		jobs: make(chan T),
	}
	wp.startWorkers(workers, workerHandler)
	return wp
}

func (wp *WorkerPool[T]) startWorkers(workers int, handler job[T]) {
	for id := 1; id <= workers; id++ {
		go wp.worker(id, handler)
	}
}

func (wp *WorkerPool[T]) worker(id int, handler job[T]) {
	for j := range wp.jobs {
		slog.Info("Worker starting job", slog.Int("workerId", id))
		handler(j)
		slog.Info("Worker finished job", slog.Int("workerId", id))
	}
}


func (wp *WorkerPool[T]) Submit(job T) {
	wp.jobs <- job
}

func (wp *WorkerPool[T]) Close() {
	close(wp.jobs)
}
