--
-- SERVER
--

-- name: CreateServer :exec
INSERT INTO server
    (id, type, name, state, labels, address, port, created_at, updated_at, cluster_id, image_url, image_id)
VALUES
    ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: ServerByID :one
SELECT
    sqlc.embed(server),
    sqlc.embed(cluster),
    -- sqlc does not support embed on left joins
    image.id AS image_id,
    image.name AS image_name,
    image.labels AS image_labels,
    image.uploaded_at AS image_uploaded_at,
    image.pushed_at AS image_pushed_at,
    image.created_at AS image_created_at,
    image.updated_at AS image_updated_at
FROM server
    JOIN cluster ON cluster.id = server.cluster_id
    LEFT JOIN image ON image.id = server.image_id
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
