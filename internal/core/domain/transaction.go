package domain

import (
	"time"

	"github.com/google/uuid"
)

// TransactionType representa el tipo de transacción
type TransactionType string

const (
	TransactionTypeIncome   TransactionType = "income"
	TransactionTypeExpense  TransactionType = "expense"
	TransactionTypeTransfer TransactionType = "transfer"
)

// Transaction representa una transacción financiera
type Transaction struct {
	ID                uuid.UUID               `json:"id" db:"id"`
	UserID            uuid.UUID               `json:"user_id" db:"user_id"`
	AccountID         uuid.UUID               `json:"account_id" db:"account_id"`
	CategoryID        *uuid.UUID              `json:"category_id,omitempty" db:"category_id"`
	Type              TransactionType         `json:"type" db:"type"`
	Amount            float64                 `json:"amount" db:"amount"`
	Currency          string                  `json:"currency" db:"currency"`
	Description       *string                 `json:"description,omitempty" db:"description"`
	Date              time.Time               `json:"date" db:"date"`
	Payee             *string                 `json:"payee,omitempty" db:"payee"`
	Tags              []string                `json:"tags" db:"tags"`
	IsRecurring       bool                    `json:"is_recurring" db:"is_recurring"`
	RecurrencePattern map[string]interface{}  `json:"recurrence_pattern,omitempty" db:"recurrence_pattern"`
	ReceiptURL        *string                 `json:"receipt_url,omitempty" db:"receipt_url"`
	CreatedAt         time.Time               `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time               `json:"updated_at" db:"updated_at"`
}

// NewTransaction crea una nueva instancia de Transaction
func NewTransaction(userID, accountID uuid.UUID, transactionType TransactionType, amount float64) *Transaction {
	return &Transaction{
		ID:        uuid.New(),
		UserID:    userID,
		AccountID: accountID,
		Type:      transactionType,
		Amount:    amount,
		Currency:  "MXN",
		Date:      time.Now(),
		Tags:      []string{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// Validate valida los campos de la transacción
func (t *Transaction) Validate() error {
	if t.UserID == uuid.Nil {
		return ErrInvalidUserID
	}
	if t.AccountID == uuid.Nil {
		return ErrInvalidAccount
	}
	if t.Amount <= 0 {
		return ErrInvalidTransaction
	}
	if t.Type != TransactionTypeIncome && t.Type != TransactionTypeExpense && t.Type != TransactionTypeTransfer {
		return ErrInvalidTransaction
	}
	return nil
}

// GetSignedAmount retorna el monto con signo según el tipo
func (t *Transaction) GetSignedAmount() float64 {
	if t.Type == TransactionTypeExpense {
		return -t.Amount
	}
	return t.Amount
}
