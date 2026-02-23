-- name: CreateInstallmentPlan :one
INSERT INTO installment_plans (book_id, account_id, category_id, name, total_amount, total_periods, interest_rate, start_date)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetInstallmentPlan :one
SELECT * FROM installment_plans WHERE id = $1;

-- name: ListInstallmentPlansByBook :many
SELECT * FROM installment_plans WHERE book_id = $1 ORDER BY created_at DESC;

-- name: PayInstallmentPeriod :one
UPDATE installment_plans
SET current_period = current_period + 1,
    status = CASE
        WHEN current_period + 1 >= total_periods THEN 'completed'
        ELSE status
    END
WHERE id = $1 AND status = 'active'
RETURNING *;

-- name: CancelInstallmentPlan :one
UPDATE installment_plans
SET status = 'cancelled'
WHERE id = $1 AND status = 'active'
RETURNING *;
