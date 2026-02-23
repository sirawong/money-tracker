package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/repository/db"
)

type accountRepo struct {
	q *db.Queries
}

func ProvideAccountRepo(q *db.Queries) domain.AccountRepository {
	return &accountRepo{q: q}
}

func (r *accountRepo) Create(ctx context.Context, params domain.CreateAccountParams) (domain.Account, error) {
	row, err := r.q.CreateAccount(ctx, db.CreateAccountParams{
		BookID:             pgtype.UUID{Bytes: params.BookID, Valid: true},
		Name:               params.Name,
		Type:               string(params.Type),
		Balance:            params.Balance,
		Currency:           &params.Currency,
		CreditLimit:        params.CreditLimit,
		BillingDate:        params.BillingDate,
		DueDate:            params.DueDate,
		IncludeBillingDate: &params.IncludeBillingDate,
	})
	if err != nil {
		return domain.Account{}, err
	}
	return toAccount(row), nil
}

func (r *accountRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Account, error) {
	row, err := r.q.GetAccount(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return domain.Account{}, errs.ErrAccountNotFound
	}
	return toAccount(row), nil
}

func (r *accountRepo) ListByBook(ctx context.Context, bookID uuid.UUID) ([]domain.Account, error) {
	rows, err := r.q.ListAccountsByBook(ctx, pgtype.UUID{Bytes: bookID, Valid: true})
	if err != nil {
		return nil, err
	}
	accounts := make([]domain.Account, len(rows))
	for i, row := range rows {
		accounts[i] = toAccount(row)
	}
	return accounts, nil
}

func (r *accountRepo) Update(ctx context.Context, params domain.UpdateAccountParams) (domain.Account, error) {
	row, err := r.q.UpdateAccount(ctx, db.UpdateAccountParams{
		ID:                 pgtype.UUID{Bytes: params.ID, Valid: true},
		Name:               params.Name,
		Type:               string(params.Type),
		Currency:           &params.Currency,
		CreditLimit:        params.CreditLimit,
		BillingDate:        params.BillingDate,
		DueDate:            params.DueDate,
		IncludeBillingDate: &params.IncludeBillingDate,
	})
	if err != nil {
		return domain.Account{}, err
	}
	return toAccount(row), nil
}

func (r *accountRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteAccount(ctx, pgtype.UUID{Bytes: id, Valid: true})
}

func toAccount(a db.Account) domain.Account {
	currency := "THB"
	if a.Currency != nil {
		currency = *a.Currency
	}
	includeBilling := false
	if a.IncludeBillingDate != nil {
		includeBilling = *a.IncludeBillingDate
	}
	return domain.Account{
		ID:                 uuid.UUID(a.ID.Bytes),
		BookID:             uuid.UUID(a.BookID.Bytes),
		Name:               a.Name,
		Type:               domain.AccountType(a.Type),
		Balance:            a.Balance,
		Currency:           currency,
		CreditLimit:        a.CreditLimit,
		BillingDate:        a.BillingDate,
		DueDate:            a.DueDate,
		IncludeBillingDate: includeBilling,
		CreatedAt:          a.CreatedAt.Time,
	}
}
