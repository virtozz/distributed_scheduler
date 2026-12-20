-- +goose Up
CREATE TABLE tasks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    type TEXT NOT NULL,
    payload jsonb NOT NULL,
    status text NOT NULL default 'pending' CHECK (
        status IN (
            'pending',
            'running',
            'completed',
            'failed',
            'dead'
        )
    ),
    idempotency_key text UNIQUE,
    attempts INT NOT NULL DEFAULT 0,
    max_attempts INT NOT NULL CHECK (max_attempts > 0),
    run_at timestamptz NOT NULL DEFAULT now(),
    locked_until timestamptz,
    last_error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX status_run_at_idx ON tasks (status, run_at);

CREATE INDEX running_locked_until_idx ON tasks (locked_until)
WHERE
    status = 'running';

-- +goose Down
DROP TABLE tasks;