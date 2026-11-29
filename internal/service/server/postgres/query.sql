--
-- SERVER
--

-- name: CreateServer :exec
INSERT INTO server
    (id, type, name, state, labels, address, port, created_at, updated_at, cluster_id, image_url)
VALUES
    ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: ServerByID :one
SELECT
    sqlc.embed(server),
    sqlc.embed(cluster)
FROM server
    JOIN cluster ON cluster.id = server.cluster_id
WHERE server.id = $1;

-- name: UpdateServer :exec
UPDATE server SET
    name = $1,
    labels = $2,
    address = $3,
    port = $4,
    updated_at = $5,
    state = $6
WHERE id = $7;

-- name: DeleteServer :exec
DELETE FROM server WHERE id = $1;

--
-- CLUSTER
--

-- name: BestCluster :one
SELECT
    cluster.*,
    COUNT(server.id) AS server_count
FROM cluster
    LEFT JOIN server ON server.cluster_id = cluster.id
WHERE cluster.slots > (SELECT COUNT(*) FROM server WHERE cluster_id = cluster.id)
GROUP BY cluster.id
ORDER BY server_count ASC, random() ASC
LIMIT 1;

--
-- IMAGE
--

-- name: CreateImage :exec
INSERT INTO image
    (id, name, labels, created_at, updated_at)
VALUES
    ($1, $2, $3, $4, $5);

-- name: UpdateImage :exec
UPDATE image SET
    uploaded_at = $1,
    pushed_at = $2,
    updated_at = $3
WHERE id = $4;

-- name: ImageByID :one
SELECT * FROM image WHERE id = $1;

-- DeleteImage :exec
DELETE FROM image WHERE id = $1;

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
