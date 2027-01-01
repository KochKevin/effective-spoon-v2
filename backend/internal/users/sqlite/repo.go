package userssqlite

import (
	"context"
	"database/sql"
	"fmt"

	"log/slog"

	sqlc "github.com/KochKevin/effective-spoon-v2/internal/infrastructure/sqlite/generated"
	"github.com/KochKevin/effective-spoon-v2/internal/money"
	"github.com/KochKevin/effective-spoon-v2/internal/users"
	userssapi "github.com/KochKevin/effective-spoon-v2/internal/users/generated"
	"github.com/google/uuid"
)

type Repo struct {
	Queries sqlc.Queries
}

// TODO: calling Create should also create the line items
func (r *Repo) GetUser(ctx context.Context, tx *sql.Tx, id uuid.UUID) (users.User, error) {
	user, err := r.Queries.WithTx(tx).GetUser(ctx, id)
	if err != nil {
		slog.Error("Error in get user query", "error", err)
		return users.User{}, err
	}

	return users.UserFrom(user.ID, user.Name, money.MoneyFrom(int(user.Balance)), users.Usercode(user.Code), userssapi.UserRole(user.Role)), nil
}

func (r *Repo) CreateTransaction(ctx context.Context, tx *sql.Tx, transaction users.Transaction) (users.Transaction, error) {

	dbObj, err := r.Queries.WithTx(tx).CreateTransaction(ctx, sqlc.CreateTransactionParams{
		ID:     transaction.Id,
		UserID: transaction.UserID,
		Amount: int64(transaction.Amount.GetAsCents()),
	})

	if err != nil {
		slog.Error("Error in get user query", "error", err)
		return users.Transaction{}, err
	}

	return users.TranscationFrom(dbObj.ID, dbObj.UserID, money.MoneyFrom(int(dbObj.Amount))), nil

}

func (r *Repo) GetUserIdByCode(ctx context.Context, tx *sql.Tx, usercode users.Usercode) (uuid.UUID, error) {

	userId, err := r.Queries.WithTx(tx).GetUserIdByCode(ctx, string(usercode))

	if err != nil {
		slog.Error("Error in get user query", "error", err)
		return uuid.Nil, err
	}

	return userId, nil

}

func (r *Repo) CreateUser(ctx context.Context, tx *sql.Tx, user users.User) error {

	err := r.Queries.WithTx(tx).CreateUser(ctx, sqlc.CreateUserParams{
		ID:   user.Id,
		Name: user.Name,
		Code: string(user.Code),
		Role: string(user.Role),
	})

	if err != nil {
		return fmt.Errorf("in create user query: %w", err)
	}

	return nil

}

func (r *Repo) GetAll(ctx context.Context, tx *sql.Tx) ([]users.User, error) {
	userModels, err := r.Queries.WithTx(tx).GetAllUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("in get user query: %w", err)
	}

	var usersResult []users.User

	for _, user := range userModels {
		usersResult = append(
			usersResult,
			users.UserFrom(
				user.ID,
				user.Name,
				money.MoneyFrom(int(user.Balance)),
				users.Usercode(user.Code),
				userssapi.UserRole(user.Role),
			),
		)
	}

	return usersResult, nil
}
