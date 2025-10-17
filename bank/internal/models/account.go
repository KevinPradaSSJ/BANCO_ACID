package models

import "time"

type Account struct {
	ID           int64     `db:"id" json:"id"`
	Owner        string    `db:"owner" json:"owner"`
	BalanceCents int64     `db:"balance_cents" json:"balanceCents"`
	CreatedAt    time.Time `db:"created_at" json:"createdAt"`
}

type LedgerEntry struct {
	ID          int64     `db:"id" json:"id"`
	AccountID   int64     `db:"account_id" json:"accountId"`
	AmountCents int64     `db:"amount_cents" json:"amountCents"`
	Type        string    `db:"type" json:"type"`
	Description *string   `db:"description" json:"description,omitempty"`
	CreatedAt   time.Time `db:"created_at" json:"createdAt"`
}