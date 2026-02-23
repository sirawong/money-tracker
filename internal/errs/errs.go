package errs

import (
	"errors"
	"fmt"
	"net/http"
)

type AppError struct {
	Message        string `json:"error_message"`
	Detail         any    `json:"detail,omitempty"`
	HttpStatusCode int    `json:"-"`
	Unwrap         error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Unwrap == nil {
		return fmt.Sprintf("message: %s", e.Message)
	}
	return fmt.Sprintf("message: %s, unwrap: %s", e.Message, e.Unwrap.Error())
}

func (e *AppError) Is(target error) bool {
	var t *AppError
	ok := errors.As(target, &t)
	if !ok {
		return false
	}
	return e.Message == t.Message && e.HttpStatusCode == t.HttpStatusCode
}

func (e *AppError) Wrap(err error, detailFormat string, args ...any) *AppError {
	return &AppError{
		Message:        e.Message,
		HttpStatusCode: e.HttpStatusCode,
		Detail:         fmt.Sprintf(detailFormat, args...),
		Unwrap:         err,
	}
}

func (e *AppError) WithError(err error) *AppError {
	return &AppError{
		Message:        e.Message,
		HttpStatusCode: e.HttpStatusCode,
		Detail:         err.Error(),
		Unwrap:         err,
	}
}

func (e *AppError) WithDetails(details any) *AppError {
	return &AppError{
		Message:        e.Message,
		HttpStatusCode: e.HttpStatusCode,
		Detail:         details,
	}
}

func (e *AppError) New(detailFormat string, args ...any) *AppError {
	return &AppError{
		Message:        e.Message,
		HttpStatusCode: e.HttpStatusCode,
		Detail:         fmt.Sprintf(detailFormat, args...),
	}
}

var (
	// Generic errors
	ErrInternal     = &AppError{Message: "Internal Server Error", HttpStatusCode: http.StatusInternalServerError}
	ErrBadRequest   = &AppError{Message: "Invalid request", HttpStatusCode: http.StatusBadRequest}
	ErrUnauthorized = &AppError{Message: "Unauthorized", HttpStatusCode: http.StatusUnauthorized}

	// Account errors
	ErrAccountNotFound  = &AppError{Message: "Account not found", HttpStatusCode: http.StatusNotFound}
	ErrAccountForbidden = &AppError{Message: "Access to account forbidden", HttpStatusCode: http.StatusForbidden}

	// Book errors
	ErrBookNotFound  = &AppError{Message: "Book not found", HttpStatusCode: http.StatusNotFound}
	ErrBookForbidden = &AppError{Message: "Access to book forbidden", HttpStatusCode: http.StatusForbidden}

	// Budget errors
	ErrBudgetNotFound  = &AppError{Message: "Budget not found", HttpStatusCode: http.StatusNotFound}
	ErrBudgetForbidden = &AppError{Message: "Access to budget forbidden", HttpStatusCode: http.StatusForbidden}

	// Category errors
	ErrCategoryNotFound  = &AppError{Message: "Category not found", HttpStatusCode: http.StatusNotFound}
	ErrCategoryForbidden = &AppError{Message: "Access to category forbidden", HttpStatusCode: http.StatusForbidden}

	// Installment errors
	ErrInstallmentNotFound    = &AppError{Message: "Installment plan not found", HttpStatusCode: http.StatusNotFound}
	ErrInstallmentForbidden   = &AppError{Message: "Access to installment plan forbidden", HttpStatusCode: http.StatusForbidden}
	ErrInstallmentNotActive   = &AppError{Message: "Installment plan is not active", HttpStatusCode: http.StatusConflict}
	ErrInstallmentAlreadyPaid = &AppError{Message: "All periods have been paid", HttpStatusCode: http.StatusConflict}

	// Saving Goal errors
	ErrSavingGoalNotFound     = &AppError{Message: "Saving goal not found", HttpStatusCode: http.StatusNotFound}
	ErrSavingGoalForbidden    = &AppError{Message: "Access to saving goal forbidden", HttpStatusCode: http.StatusForbidden}
	ErrWithdrawExceedsBalance = &AppError{Message: "Withdraw amount exceeds current savings", HttpStatusCode: http.StatusUnprocessableEntity}

	// Transaction errors
	ErrTransactionNotFound  = &AppError{Message: "Transaction not found", HttpStatusCode: http.StatusNotFound}
	ErrTransactionForbidden = &AppError{Message: "Access to transaction forbidden", HttpStatusCode: http.StatusForbidden}
	ErrInsufficientBalance  = &AppError{Message: "Insufficient balance", HttpStatusCode: http.StatusUnprocessableEntity}
	ErrSameAccount          = &AppError{Message: "From and to account must be different", HttpStatusCode: http.StatusBadRequest}
	ErrInvalidClaimRef      = &AppError{Message: "Parent transaction must be a claim", HttpStatusCode: http.StatusBadRequest}

	// User errors
	ErrDuplicateEmail     = &AppError{Message: "Email already registered", HttpStatusCode: http.StatusConflict}
	ErrUserNotFound       = &AppError{Message: "User not found", HttpStatusCode: http.StatusNotFound}
	ErrInvalidCredentials = &AppError{Message: "Invalid email or password", HttpStatusCode: http.StatusUnauthorized}
)
