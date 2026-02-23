-- name: CreateSavingGoal :one
INSERT INTO saving_goals (book_id, name, target_amount, current_amount, deadline)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetSavingGoal :one
SELECT * FROM saving_goals WHERE id = $1;

-- name: ListSavingGoalsByBook :many
SELECT * FROM saving_goals WHERE book_id = $1 ORDER BY created_at DESC;

-- name: UpdateSavingGoal :one
UPDATE saving_goals SET name = $2, target_amount = $3, deadline = $4
WHERE id = $1 RETURNING *;

-- name: DeleteSavingGoal :exec
DELETE FROM saving_goals WHERE id = $1;

-- name: AdjustSavingGoalAmount :one
UPDATE saving_goals SET current_amount = current_amount + $2
WHERE id = $1 RETURNING *;
