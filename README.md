# TaskForge

A lightweight task queue engine written in Go.

TaskForge is a personal project focused on exploring task processing, concurrency, persistent storage, and reliable background job execution.

## Current features (v0.1.0)

- In-memory FIFO task queue
- Task validation and UUID generation
- Handler registration and lookup
- Sequential task execution
- Error handling without interrupting task processing
- Structured logging using `log/slog`
- Unit tests using the standard `testing` package

## Architecture

| Component | Responsibility |
|---|---|
| Task | Stores task metadata and payload |
| Queue | Stores tasks in FIFO order |
| Registry | Maps task names to handlers |
| Worker | Retrieves and executes tasks |
| Handlers | Implements task-specific logic |

## Getting started

Run the application:

```bash
go run .
```

Run tests:

```bash
go test ./...
```

Check test coverage:

```bash
go test ./... -cover
```

Run static analysis:

```bash
go vet ./...
```

## Roadmap

- [x] v0.1 — Sequential in-memory task queue
- [ ] v0.2 — Concurrent worker pool and graceful shutdown
- [ ] v0.3 — PostgreSQL-backed persistent queue
- [ ] v0.4 — Retries, exponential backoff and dead-letter queue
- [ ] v0.5 — Task scheduling
- [ ] v0.6 — CLI and metrics

## Technologies

- Go
- Google UUID
- Standard library: `testing`, `log/slog`, `errors`

## Project status

Under active development.