-- name: RetrieveChirps :many
SELECT 
 *
FROM 
 chirps
ORDER BY
 created_at ASC;

-- name: RetrieveChirp :one
SELECT
 *
FROM
 chirps
WHERE
 id = $1;