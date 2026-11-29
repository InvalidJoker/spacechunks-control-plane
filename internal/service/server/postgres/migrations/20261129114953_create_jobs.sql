-- migrate:up
CREATE TYPE job_state AS ENUM ('PENDING', 'RUNNING', 'COMPLETED', 'FAILED');

CREATE TABLE job (
    id UUID PRIMARY KEY,
    project_id UUID NOT NULL,
    resource_id UUID NOT NULL,
    state job_state NOT NULL DEFAULT 'PENDING',
    error JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- migrate:down

