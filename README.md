# TaskForge

A lightweight concurrent task queue engine written in Go.

TaskForge is a personal project focused on exploring concurrent task
processing, persistent storage, and reliable background job execution.

## Current features (v0.2.0)

- In-memory FIFO task queue based on buffered channels
- Configurable queue capacity
- Task validation and UUID generation
- Handler registration and lookup
- Concurrent task execution using a configurable worker pool
- Blocking enqueue and dequeue operations
- Context-based cancellation and timeouts
- Graceful shutdown with queue draining
- Error handling without interrupting task processing
- Structured logging using `log/slog`
- Unit and concurrency tests

## Architecture

| Component | Responsibility |
|---|---|
| Task | Stores task metadata and payload |
| Queue | Manages tasks using a buffered channel |
| Registry | Maps task names to handlers |
| Worker | Retrieves and executes tasks |
| WorkerPool | Manages concurrent workers and their lifecycle |
| Handlers | Implements task-specific logic |

## Project structure

```text
taskforge/
├── cmd/
│   └── main.go
├── internal/
│   ├── handlers/
│   │   ├── handles.go
│   │   └── handler_test.go
│   ├── task.go
│   ├── task_test.go
│   ├── queue.go
│   ├── queue_test.go
│   ├── registry.go
│   ├── registry_test.go
│   ├── worker.go
│   ├── worker_test.go
│   ├── pool.go
│   └── pool_test.go
├── go.mod
├── go.sum
└── README.md
```

## Available handlers

| Handler | Description |
|---|---|
| print_message | Prints a string message |
| calculate_sum | Calculates the sum of integer values |
| sleep_task | Simulates a long-running cancellable task |
| always_fail | Returns an error to demonstrate failure handling |

## Concurrency model

TaskForge uses a shared buffered channel as a task queue.

Multiple workers consume tasks from the same queue and execute
their registered handlers concurrently.

Worker synchronization is managed using `sync.WaitGroup`.
Cancellation and timeouts are handled through `context.Context`.

Tasks are retrieved in FIFO order, but their completion order
is not guaranteed when multiple workers are running.

## Getting started

Install project dependencies:

```bash
go mod download
```

Run the application:

```bash
go run ./cmd
```

Press Ctrl+C to request a graceful shutdown.

## Testing

Run all tests:

```bash
go test ./...
```

Check for data races:

```bash
go test -race ./...
```

Check test coverage:

```bash
go test ./... -cover
```

Run static analysis:

```bash
go vet ./...
```

## Current limitations

- Tasks are stored in memory and are lost when the process terminates.
- Failed tasks are not automatically retried.
- Handler registration must be completed before starting the worker pool.
- Task completion order is not guaranteed.
- Cancellation of running tasks requires cooperation from their handlers.

## Roadmap

- [x] v0.1 — Sequential in-memory task queue
- [x] v0.2 — Concurrent worker pool and graceful shutdown
- [ ] v0.3 — PostgreSQL-backed persistent queue
- [ ] v0.4 — Retries, exponential backoff and dead-letter queue
- [ ] v0.5 — Task scheduling
- [ ] v0.6 — CLI and metrics

## Technologies

- Go
- Google UUID
- Goroutines and channels
- `context`
- `sync` and `sync/atomic`
- `os/signal`
- `log/slog`
- `testing`

## Project status

Under active development.