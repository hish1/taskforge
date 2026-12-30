-- +goose Up
CREATE TYPE task_status AS ENUM (
    'pending',
    'running',
    'completed',
    'failed'
);

CREATE TABLE tasks (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    status task_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    last_error TEXT
);

CREATE INDEX idx_tasks_pending
ON tasks (created_at, id)
WHERE status = 'pending';

-- +goose Down
DROP TABLE TASKS;
DROP TYPE task_status;
