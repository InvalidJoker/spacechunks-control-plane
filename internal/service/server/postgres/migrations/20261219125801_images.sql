-- migrate:up
CREATE TABLE image (
    id UUID PRIMARY KEY,
    name VARCHAR(256) NOT NULL DEFAULT '',
    labels JSONB NOT NULL DEFAULT '{}',
    uploaded BOOL NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- migrate:down

