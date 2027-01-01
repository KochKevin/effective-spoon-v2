package users

import (
	"context"
	"errors"
	"log/slog"

	authservice "github.com/KochKevin/effective-spoon-v2/internal/auth/service"
	userssapi "github.com/KochKevin/effective-spoon-v2/internal/users/generated"
	"github.com/google/uuid"
)

type Service interface {
	GetUser(ctx context.Context, userId uuid.UUID) (User, error)
}

type Api struct {
	Service Service
}

// GetUsersCurrent implements [userssapi.StrictServerInterface].
func (a *Api) GetUsersCurrent(ctx context.Context, request userssapi.GetUsersCurrentRequestObject) (userssapi.GetUsersCurrentResponseObject, error) {
	userId, ok := authservice.UserIdFrom(ctx)
	if !ok {
		err := errors.New("cannot get user_id from context")
		slog.Error(err.Error())
		return userssapi.GetUsersCurrent5XXResponse{StatusCode: 500}, nil
	}

	user, err := a.Service.GetUser(ctx, userId)
	if err != nil {
		slog.Error("get user", "err", err)
		return userssapi.GetUsersCurrent5XXResponse{StatusCode: 500}, nil
	}

	return userssapi.GetUsersCurrent200JSONResponse{
		UserId:  user.Id.String(),
		Name:    user.Name,
		Balance: user.Balance.GetAsEuro(),
		Role:    user.Role,
	}, nil
}
