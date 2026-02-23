-- name: CreateBudget :one
INSERT INTO budgets (book_id, name, amount, period, start_date)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetBudget :one
SELECT * FROM budgets WHERE id = $1;

-- name: ListBudgetsByBook :many
SELECT * FROM budgets WHERE book_id = $1 ORDER BY created_at DESC;

-- name: UpdateBudget :one
UPDATE budgets SET name = $2, amount = $3, period = $4, start_date = $5
WHERE id = $1 RETURNING *;

-- name: DeleteBudget :exec
DELETE FROM budgets WHERE id = $1;

-- name: AddBudgetCategory :exec
INSERT INTO budget_categories (budget_id, category_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemoveBudgetCategory :exec
DELETE FROM budget_categories WHERE budget_id = $1 AND category_id = $2;

-- name: ListBudgetCategoryIDs :many
SELECT category_id FROM budget_categories WHERE budget_id = $1;

-- name: GetBudgetConsumption :one
SELECT COALESCE(SUM(t.amount), 0::numeric)::numeric AS consumed
FROM transactions t
WHERE t.book_id = $1
  AND t.type = 'expense'
  AND t.transaction_date BETWEEN $2 AND $3
  AND t.category_id IN (
    SELECT bc.category_id FROM budget_categories bc WHERE bc.budget_id = $4
    UNION
    SELECT c.id FROM categories c
    JOIN budget_categories bc ON c.parent_id = bc.category_id
    WHERE bc.budget_id = $4
  );
