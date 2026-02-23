-- name: GetCashFlowMonthly :many
SELECT
    DATE_TRUNC('month', transaction_date::timestamp)::date AS period,
    COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0::numeric END), 0::numeric)::numeric AS income,
    COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0::numeric END), 0::numeric)::numeric AS expense,
    (COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0::numeric END), 0::numeric) -
     COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0::numeric END), 0::numeric))::numeric AS net_flow
FROM transactions
WHERE book_id = $1
  AND type IN ('income', 'expense')
  AND transaction_date BETWEEN $2 AND $3
GROUP BY period
ORDER BY period;

-- name: GetCashFlowYearly :many
SELECT
    DATE_TRUNC('year', transaction_date::timestamp)::date AS period,
    COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0::numeric END), 0::numeric)::numeric AS income,
    COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0::numeric END), 0::numeric)::numeric AS expense,
    (COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0::numeric END), 0::numeric) -
     COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0::numeric END), 0::numeric))::numeric AS net_flow
FROM transactions
WHERE book_id = $1
  AND type IN ('income', 'expense')
  AND transaction_date BETWEEN $2 AND $3
GROUP BY period
ORDER BY period;

-- name: GetSpendingBreakdown :many
SELECT
    c.id,
    c.name,
    c.parent_id,
    SUM(t.amount)::numeric AS total
FROM transactions t
JOIN categories c ON t.category_id = c.id
WHERE t.book_id = $1
  AND t.type = 'expense'
  AND t.transaction_date BETWEEN $2 AND $3
GROUP BY c.id, c.name, c.parent_id
ORDER BY total DESC;

-- name: GetNetWorth :one
SELECT
    COALESCE(SUM(CASE WHEN type IN ('cash', 'bank') THEN balance ELSE 0::numeric END), 0::numeric)::numeric AS assets,
    COALESCE(SUM(CASE WHEN type IN ('credit_card', 'liability') THEN balance ELSE 0::numeric END), 0::numeric)::numeric AS liabilities
FROM accounts
WHERE book_id = $1;

-- name: GetCreditCardAccounts :many
SELECT id, name, balance, credit_limit, billing_date, due_date
FROM accounts
WHERE book_id = $1 AND type = 'credit_card';

-- name: GetClaimExposure :one
SELECT
    COALESCE(SUM(CASE WHEN type = 'claim' THEN amount ELSE 0::numeric END), 0::numeric)::numeric AS receivables,
    COALESCE(SUM(CASE WHEN type = 'refund' THEN amount ELSE 0::numeric END), 0::numeric)::numeric AS recovered
FROM transactions
WHERE book_id = $1;
