package users

import (
	"context"
	"errors"
	"log/slog"

	"github.com/KochKevin/effective-spoon-v2/internal/apperrors"
	authservice "github.com/KochKevin/effective-spoon-v2/internal/auth/service"
	userssapi "github.com/KochKevin/effective-spoon-v2/internal/users/generated"
	"github.com/google/uuid"
)

type Service interface {
	GetUser(ctx context.Context, userId uuid.UUID) (user User, err error)
	GetAll(ctx context.Context, userId uuid.UUID) ([]User, error)
}

type Api struct {
	Service Service
}

func (a *Api) toDto(user User) userssapi.User {
	return userssapi.User{
		UserId:  user.Id.String(),
		Name:    user.Name,
		Role:    user.Role,
		Balance: user.Balance.GetAsEuro(),
	}
}

func (a *Api) toDtos(users []User) (userDtos []userssapi.User) {

	for _, user := range users {
		userDtos = append(userDtos, a.toDto(user))
	}

	return userDtos
}

// GetUsers implements [userssapi.StrictServerInterface].
func (a *Api) GetUsers(ctx context.Context, request userssapi.GetUsersRequestObject) (userssapi.GetUsersResponseObject, error) {
	userId, ok := authservice.UserIdFrom(ctx)
	if !ok {
		err := errors.New("cannot get user_id from context")
		slog.Error(err.Error())
		return userssapi.GetUsers5XXResponse{StatusCode: 500}, nil
	}

	users, err := a.Service.GetAll(ctx, userId)
	if err != nil {
		if errors.Is(err, apperrors.ErrUnauthorized) {
			return userssapi.GetUsers401Response{}, nil
		}
		if errors.Is(err, apperrors.ErrForbidden) {
			return userssapi.GetUsers403Response{}, nil
		}
		return userssapi.GetUsers5XXResponse{StatusCode: 500}, nil
	}

	return userssapi.GetUsers200JSONResponse(a.toDtos(users)), nil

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

	return userssapi.GetUsersCurrent200JSONResponse(a.toDto(user)), nil
}
