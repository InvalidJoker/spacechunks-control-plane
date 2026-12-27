--
-- SERVER
--

-- name: CreateMinigameServer :exec
INSERT INTO minigame_server
    (id, name, state, labels, address, port, created_at, updated_at, cluster_id, image_url, image_id)
VALUES
    ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: MinigameServerByID :one
SELECT
    sqlc.embed(minigame_server),
    sqlc.embed(cluster),
    sqlc.embed(image)
FROM minigame_server
    JOIN cluster ON cluster.id = minigame_server.cluster_id
    JOIN image ON image.id = minigame_server.image_id
WHERE minigame_server.id = $1;

-- name: UpdateServer :exec
UPDATE minigame_server SET
    state = $1,
    address = $2,
    port = $3,
    updated_at = $4
WHERE id = $5;

-- name: DeleteMinigameServer :exec
DELETE FROM minigame_server WHERE id = $1;

--
-- CLUSTER
--

-- name: BestCluster :one
SELECT
    cluster.*,
    COUNT(minigame_server.id) AS server_count
FROM cluster
    LEFT JOIN minigame_server ON minigame_server.cluster_id = cluster.id
WHERE cluster.slots > (SELECT COUNT(*) FROM minigame_server WHERE cluster_id = cluster.id)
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
