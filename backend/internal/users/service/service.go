package userservice

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"github.com/KochKevin/effective-spoon-v2/internal/infrastructure"
	"github.com/KochKevin/effective-spoon-v2/internal/users"
	userssapi "github.com/KochKevin/effective-spoon-v2/internal/users/generated"
)

type Repo interface {
	GetUser(ctx context.Context, tx *sql.Tx, id uuid.UUID) (users.User, error)
	GetAll(ctx context.Context, tx *sql.Tx) ([]users.User, error)
	CreateTransaction(ctx context.Context, tx *sql.Tx, transaction users.Transaction) (users.Transaction, error)
}

type Service struct {
	Txm  *infrastructure.TxManager
	Repo Repo
}

// GetAll implements [users.Service]
func (s *Service) GetAll(ctx context.Context, userId uuid.UUID) ([]users.User, error) {

	var usersResult []users.User

	err := s.Txm.WithTx(context.Background(), func(tx *sql.Tx) error {

		cUser, err := s.Repo.GetUser(ctx, tx, userId)

		if err != nil {
			return fmt.Errorf("getting current user: %w", err)
		}

		if cUser.Role != userssapi.UserRoleAdmin {
			return users.ErrNotAdmin
		}

		usersResult, err = s.Repo.GetAll(ctx, tx)
		if err != nil {
			return fmt.Errorf("getting all users: %w", err)
		}

		return nil

	})

	if err != nil {
		return nil, fmt.Errorf("in transaction: %w", err)
	}

	return usersResult, nil
}

// GetUser implements [users.Service].
func (s *Service) GetUser(ctx context.Context, userId uuid.UUID) (user users.User, err error) {

	err = s.Txm.WithTx(context.Background(), func(tx *sql.Tx) error {

		user, err = s.Repo.GetUser(ctx, tx, userId)

		if err != nil {
			return fmt.Errorf("getting user: %w", err)
		}

		return nil

	})

	if err != nil {
		return users.User{}, fmt.Errorf("in transaction: %w", err)
	}

	return user, nil

}

func (s *Service) CreateTransactionTx(ctx context.Context, tx *sql.Tx, transaction users.Transaction) error {

	_, err := s.Repo.CreateTransaction(ctx, tx, transaction)
	return err

}
