package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/kevinprada/bank/internal/models"
)

type AccountRepository interface {
	Create(ctx context.Context, tx *sqlx.Tx, owner string) (models.Account, error)
	GetByID(ctx context.Context, q sqlx.ExtContext, id int64) (models.Account, error)
	UpdateBalance(ctx context.Context, tx *sqlx.Tx, id int64, delta int64) error
	InsertLedger(ctx context.Context, tx *sqlx.Tx, e models.LedgerEntry) error
}

type accountRepository struct{}

func NewAccountRepository() AccountRepository { return &accountRepository{} }

func (r *accountRepository) Create(ctx context.Context, tx *sqlx.Tx, owner string) (models.Account, error) {
	res, err := tx.ExecContext(ctx, `INSERT INTO accounts(owner) VALUES(?)`, owner)
	if err != nil {
		return models.Account{}, fmt.Errorf("create account: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return models.Account{}, fmt.Errorf("last insert id: %w", err)
	}
	return r.GetByID(ctx, tx, id)
}

func (r *accountRepository) GetByID(ctx context.Context, q sqlx.ExtContext, id int64) (models.Account, error) {
	var a models.Account
	if err := sqlx.GetContext(ctx, q, &a, `SELECT id, owner, balance_cents, created_at FROM accounts WHERE id = ?`, id); err != nil {
		if err == sql.ErrNoRows {
			return models.Account{}, fmt.Errorf("account %d not found", id)
		}
		return models.Account{}, fmt.Errorf("get account: %w", err)
	}
	return a, nil
}

func (r *accountRepository) UpdateBalance(ctx context.Context, tx *sqlx.Tx, id int64, delta int64) error {
	// Guard against negative balances at DB level
	res, err := tx.ExecContext(ctx, `UPDATE accounts SET balance_cents = balance_cents + ? WHERE id = ?`, delta, id)
	if err != nil {
		return fmt.Errorf("update balance: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("account %d not found", id)
	}
	return nil
}

func (r *accountRepository) InsertLedger(ctx context.Context, tx *sqlx.Tx, e models.LedgerEntry) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO ledger_entries(account_id, amount_cents, type, description) VALUES(?, ?, ?, ?)`, e.AccountID, e.AmountCents, e.Type, e.Description)
	if err != nil {
		return fmt.Errorf("insert ledger: %w", err)
	}
	return nil
}