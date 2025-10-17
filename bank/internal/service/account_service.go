package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/kevinprada/bank/internal/db"
	"github.com/kevinprada/bank/internal/models"
	"github.com/kevinprada/bank/internal/repository"
)

type AccountService interface {
	CreateAccount(ctx context.Context, owner string) (models.Account, error)
	Deposit(ctx context.Context, accountID int64, amountCents int64, description *string) (models.Account, error)
	Withdraw(ctx context.Context, accountID int64, amountCents int64, description *string) (models.Account, error)
	Transfer(ctx context.Context, fromID, toID int64, amountCents int64, description *string) (models.Account, models.Account, error)
	Get(ctx context.Context, id int64) (models.Account, error)
}

type accountService struct {
	db  *sqlx.DB
	repo repository.AccountRepository
}

func NewAccountService(dbh *sqlx.DB, repo repository.AccountRepository) AccountService {
	return &accountService{db: dbh, repo: repo}
}

func (s *accountService) CreateAccount(ctx context.Context, owner string) (models.Account, error) {
	var out models.Account
	if err := db.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		acc, err := s.repo.Create(ctx, tx, owner)
		if err != nil {
			return err
		}
		out = acc
		return nil
	}); err != nil {
		return models.Account{}, err
	}
	return out, nil
}

func (s *accountService) Deposit(ctx context.Context, accountID int64, amountCents int64, description *string) (models.Account, error) {
	if amountCents <= 0 {
		return models.Account{}, errors.New("amount must be positive")
	}
	var out models.Account
	if err := db.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		if err := s.repo.UpdateBalance(ctx, tx, accountID, amountCents); err != nil {
			return err
		}
		if err := s.repo.InsertLedger(ctx, tx, models.LedgerEntry{
			AccountID:   accountID,
			AmountCents: amountCents,
			Type:        "deposit",
			Description: description,
		}); err != nil {
			return err
		}
		acc, err := s.repo.GetByID(ctx, tx, accountID)
		if err != nil {
			return err
		}
		out = acc
		return nil
	}); err != nil {
		return models.Account{}, err
	}
	return out, nil
}

func (s *accountService) Withdraw(ctx context.Context, accountID int64, amountCents int64, description *string) (models.Account, error) {
	if amountCents <= 0 {
		return models.Account{}, errors.New("amount must be positive")
	}
	var out models.Account
	if err := db.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		acc, err := s.repo.GetByID(ctx, tx, accountID)
		if err != nil {
			return err
		}
		if acc.BalanceCents < amountCents {
			return fmt.Errorf("insufficient funds")
		}
		if err := s.repo.UpdateBalance(ctx, tx, accountID, -amountCents); err != nil {
			return err
		}
		if err := s.repo.InsertLedger(ctx, tx, models.LedgerEntry{
			AccountID:   accountID,
			AmountCents: -amountCents,
			Type:        "withdraw",
			Description: description,
		}); err != nil {
			return err
		}
		acc, err = s.repo.GetByID(ctx, tx, accountID)
		if err != nil {
			return err
		}
		out = acc
		return nil
	}); err != nil {
		return models.Account{}, err
	}
	return out, nil
}

func (s *accountService) Transfer(ctx context.Context, fromID, toID int64, amountCents int64, description *string) (models.Account, models.Account, error) {
	if amountCents <= 0 {
		return models.Account{}, models.Account{}, errors.New("amount must be positive")
	}
	var fromAcc, toAcc models.Account
	if err := db.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		fa, err := s.repo.GetByID(ctx, tx, fromID)
		if err != nil {
			return err
		}
		if fa.BalanceCents < amountCents {
			return fmt.Errorf("insufficient funds")
		}
		if err := s.repo.UpdateBalance(ctx, tx, fromID, -amountCents); err != nil {
			return err
		}
		if err := s.repo.UpdateBalance(ctx, tx, toID, amountCents); err != nil {
			return err
		}
		if err := s.repo.InsertLedger(ctx, tx, models.LedgerEntry{AccountID: fromID, AmountCents: -amountCents, Type: "transfer", Description: description}); err != nil {
			return err
		}
		if err := s.repo.InsertLedger(ctx, tx, models.LedgerEntry{AccountID: toID, AmountCents: amountCents, Type: "transfer", Description: description}); err != nil {
			return err
		}
		fa, err = s.repo.GetByID(ctx, tx, fromID)
		if err != nil {
			return err
		}
		ta, err := s.repo.GetByID(ctx, tx, toID)
		if err != nil {
			return err
		}
		fromAcc, toAcc = fa, ta
		return nil
	}); err != nil {
		return models.Account{}, models.Account{}, err
	}
	return fromAcc, toAcc, nil
}

func (s *accountService) Get(ctx context.Context, id int64) (models.Account, error) {
	return s.repo.GetByID(ctx, s.db, id)
}