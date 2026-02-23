package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"

	"github.com/siraphopw/money-tracker/internal/domain"
	db "github.com/siraphopw/money-tracker/internal/repository/db"
)

type analyticsRepo struct {
	q *db.Queries
}

func ProvideAnalyticsRepo(q *db.Queries) domain.AnalyticsRepository {
	return &analyticsRepo{q: q}
}

func (r *analyticsRepo) GetCashFlowMonthly(ctx context.Context, bookID uuid.UUID, from, to time.Time) ([]domain.CashFlowPeriod, error) {
	rows, err := r.q.GetCashFlowMonthly(ctx, db.GetCashFlowMonthlyParams{
		BookID:            pgtype.UUID{Bytes: bookID, Valid: true},
		TransactionDate:   pgtype.Date{Time: from, Valid: true},
		TransactionDate_2: pgtype.Date{Time: to, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	result := make([]domain.CashFlowPeriod, len(rows))
	for i, row := range rows {
		result[i] = domain.CashFlowPeriod{
			Period:  row.Period.Time,
			Income:  row.Income,
			Expense: row.Expense,
			NetFlow: row.NetFlow,
		}
	}
	return result, nil
}

func (r *analyticsRepo) GetCashFlowYearly(ctx context.Context, bookID uuid.UUID, from, to time.Time) ([]domain.CashFlowPeriod, error) {
	rows, err := r.q.GetCashFlowYearly(ctx, db.GetCashFlowYearlyParams{
		BookID:            pgtype.UUID{Bytes: bookID, Valid: true},
		TransactionDate:   pgtype.Date{Time: from, Valid: true},
		TransactionDate_2: pgtype.Date{Time: to, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	result := make([]domain.CashFlowPeriod, len(rows))
	for i, row := range rows {
		result[i] = domain.CashFlowPeriod{
			Period:  row.Period.Time,
			Income:  row.Income,
			Expense: row.Expense,
			NetFlow: row.NetFlow,
		}
	}
	return result, nil
}

func (r *analyticsRepo) GetSpendingBreakdown(ctx context.Context, bookID uuid.UUID, from, to time.Time) ([]domain.SpendingItem, error) {
	rows, err := r.q.GetSpendingBreakdown(ctx, db.GetSpendingBreakdownParams{
		BookID:            pgtype.UUID{Bytes: bookID, Valid: true},
		TransactionDate:   pgtype.Date{Time: from, Valid: true},
		TransactionDate_2: pgtype.Date{Time: to, Valid: true},
	})
	if err != nil {
		return nil, err
	}

	var grandTotal decimal.Decimal
	for _, row := range rows {
		grandTotal = grandTotal.Add(row.Total)
	}

	result := make([]domain.SpendingItem, len(rows))
	for i, row := range rows {
		var pct decimal.Decimal
		if grandTotal.IsPositive() {
			pct = row.Total.Div(grandTotal).Mul(decimal.NewFromInt(100))
		}
		var parentID *uuid.UUID
		if row.ParentID.Valid {
			id := uuid.UUID(row.ParentID.Bytes)
			parentID = &id
		}
		result[i] = domain.SpendingItem{
			CategoryID:   uuid.UUID(row.ID.Bytes),
			CategoryName: row.Name,
			ParentID:     parentID,
			Total:        row.Total,
			Percentage:   pct,
		}
	}
	return result, nil
}

func (r *analyticsRepo) GetNetWorth(ctx context.Context, bookID uuid.UUID) (domain.NetWorth, error) {
	row, err := r.q.GetNetWorth(ctx, pgtype.UUID{Bytes: bookID, Valid: true})
	if err != nil {
		return domain.NetWorth{}, err
	}
	return domain.NetWorth{
		Assets:      row.Assets,
		Liabilities: row.Liabilities,
		Total:       row.Assets.Sub(row.Liabilities),
	}, nil
}

func (r *analyticsRepo) GetCreditCardSummary(ctx context.Context, bookID uuid.UUID) ([]domain.CreditCardSummary, error) {
	rows, err := r.q.GetCreditCardAccounts(ctx, pgtype.UUID{Bytes: bookID, Valid: true})
	if err != nil {
		return nil, err
	}
	result := make([]domain.CreditCardSummary, len(rows))
	for i, row := range rows {
		var limit, available, utilization decimal.Decimal
		if row.CreditLimit != nil {
			limit = *row.CreditLimit
			available = limit.Sub(row.Balance)
			if limit.IsPositive() {
				utilization = row.Balance.Div(limit).Mul(decimal.NewFromInt(100))
			}
		}
		result[i] = domain.CreditCardSummary{
			AccountID:      uuid.UUID(row.ID.Bytes),
			Name:           row.Name,
			Balance:        row.Balance,
			CreditLimit:    limit,
			Available:      available,
			UtilizationPct: utilization,
			BillingDate:    row.BillingDate,
			DueDate:        row.DueDate,
		}
	}
	return result, nil
}

func (r *analyticsRepo) GetClaimExposure(ctx context.Context, bookID uuid.UUID) (domain.ClaimExposure, error) {
	row, err := r.q.GetClaimExposure(ctx, pgtype.UUID{Bytes: bookID, Valid: true})
	if err != nil {
		return domain.ClaimExposure{}, err
	}
	return domain.ClaimExposure{
		Receivables: row.Receivables,
		Recovered:   row.Recovered,
		Outstanding: row.Receivables.Sub(row.Recovered),
	}, nil
}
