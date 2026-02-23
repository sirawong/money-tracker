-- name: CreateTransaction :one
INSERT INTO transactions (book_id, from_account_id, to_account_id, category_id, amount, type, note, tags, transaction_date, parent_transaction_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: GetTransaction :one
SELECT * FROM transactions WHERE id = $1;

-- name: ListTransactionsByBook :many
SELECT * FROM transactions
WHERE book_id = $1
ORDER BY transaction_date DESC, created_at DESC;

-- name: AddAccountBalance :one
UPDATE accounts SET balance = balance + $2 WHERE id = $1 RETURNING *;

-- name: GetAccountForUpdate :one
SELECT * FROM accounts WHERE id = $1 FOR UPDATE;

