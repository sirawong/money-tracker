-- name: CreateBook :one
INSERT INTO books (user_id, name, icon, color)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetBook :one
SELECT * FROM books WHERE id = $1 LIMIT 1;

-- name: ListBooksByUser :many
SELECT * FROM books WHERE user_id = $1 ORDER BY created_at DESC;

-- name: UpdateBook :one
UPDATE books
SET name = $2, icon = $3, color = $4
WHERE id = $1
RETURNING *;

-- name: DeleteBook :exec
DELETE FROM books WHERE id = $1;
