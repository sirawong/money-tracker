package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/repository/db"
)

type transactionRepo struct {
	q *db.Queries
}

func ProvideTransactionRepo(q *db.Queries) domain.TransactionRepository {
	return &transactionRepo{q: q}
}

func (r *transactionRepo) Create(ctx context.Context, params domain.CreateTransactionParams) (domain.Transaction, error) {
	txDate := pgtype.Date{Valid: true}
	if !params.TransactionDate.IsZero() {
		txDate.Time = params.TransactionDate
	} else {
		txDate.Time = time.Now()
	}

	row, err := r.q.CreateTransaction(ctx, db.CreateTransactionParams{
		BookID:              pgtype.UUID{Bytes: params.BookID, Valid: true},
		FromAccountID:       uuidPtrToUUID(params.FromAccountID),
		ToAccountID:         uuidPtrToUUID(params.ToAccountID),
		CategoryID:          uuidPtrToUUID(params.CategoryID),
		Amount:              params.Amount,
		Type:                string(params.Type),
		Note:                params.Note,
		Tags:                params.Tags,
		TransactionDate:     txDate,
		ParentTransactionID: uuidPtrToUUID(params.ParentTransactionID),
	})
	if err != nil {
		return domain.Transaction{}, err
	}
	return toTransaction(row), nil
}

func (r *transactionRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Transaction, error) {
	row, err := r.q.GetTransaction(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return domain.Transaction{}, errs.ErrTransactionNotFound
	}
	return toTransaction(row), nil
}

func (r *transactionRepo) ListByBook(ctx context.Context, bookID uuid.UUID) ([]domain.Transaction, error) {
	rows, err := r.q.ListTransactionsByBook(ctx, pgtype.UUID{Bytes: bookID, Valid: true})
	if err != nil {
		return nil, err
	}
	txs := make([]domain.Transaction, len(rows))
	for i, row := range rows {
		txs[i] = toTransaction(row)
	}
	return txs, nil
}

func toTransaction(t db.Transaction) domain.Transaction {
	return domain.Transaction{
		ID:                  uuid.UUID(t.ID.Bytes),
		BookID:              uuid.UUID(t.BookID.Bytes),
		FromAccountID:       uuidToPtr(t.FromAccountID),
		ToAccountID:         uuidToPtr(t.ToAccountID),
		CategoryID:          uuidToPtr(t.CategoryID),
		Amount:              t.Amount,
		Type:                domain.TransactionType(t.Type),
		Note:                t.Note,
		Tags:                t.Tags,
		TransactionDate:     t.TransactionDate.Time,
		ParentTransactionID: uuidToPtr(t.ParentTransactionID),
		CreatedAt:           t.CreatedAt.Time,
	}
}

func uuidPtrToUUID(u *uuid.UUID) pgtype.UUID {
	if u == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *u, Valid: true}
}

func uuidToPtr(u pgtype.UUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	id := uuid.UUID(u.Bytes)
	return &id
}
