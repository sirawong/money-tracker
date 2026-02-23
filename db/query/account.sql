-- name: CreateAccount :one
INSERT INTO accounts (book_id, name, type, balance, currency, credit_limit, billing_date, due_date, include_billing_date)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetAccount :one
SELECT * FROM accounts WHERE id = $1;

-- name: ListAccountsByBook :many
SELECT * FROM accounts WHERE book_id = $1 ORDER BY created_at;

-- name: UpdateAccount :one
UPDATE accounts
SET name = $2,
    type = $3,
    currency = $4,
    credit_limit = $5,
    billing_date = $6,
    due_date = $7,
    include_billing_date = $8
WHERE id = $1
RETURNING *;

-- name: DeleteAccount :exec
DELETE FROM accounts WHERE id = $1;
