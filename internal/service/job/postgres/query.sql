--
-- JOB
--

-- name: CreateJob :exec
INSERT INTO job
    (id, project_id, resource_id, state, error, created_at, updated_at)
VALUES
    ($1, $2, $3, $4, $5, $6, $7);

-- name: JobByID :one
SELECT * FROM job
WHERE id = $1 AND project_id = $2;

-- name: UpdateJob :execrows
UPDATE job SET
    state = $1,
    error = $2,
    updated_at = $3
WHERE id = $4;
