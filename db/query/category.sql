-- name: CreateCategory :one
INSERT INTO categories (book_id, parent_id, name, type, icon, color)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetCategory :one
SELECT * FROM categories WHERE id = $1 LIMIT 1;

-- name: ListCategoriesByBook :many
SELECT * FROM categories WHERE book_id = $1 ORDER BY created_at;

-- name: UpdateCategory :one
UPDATE categories
SET name = $2, icon = $3, color = $4
WHERE id = $1
RETURNING *;

-- name: DeleteCategory :exec
DELETE FROM categories WHERE id = $1;
