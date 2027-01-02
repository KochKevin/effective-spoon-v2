package users

import (
	"github.com/KochKevin/effective-spoon-v2/internal/money"
	userssapi "github.com/KochKevin/effective-spoon-v2/internal/users/generated"
	"github.com/google/uuid"
)

type Usercode string

func NewUser(name string, startBalance money.Money, code Usercode, role userssapi.UserRole) User {
	return User{
		Id:      uuid.New(),
		Name:    name,
		Balance: startBalance,
		Code:    code,
		Role:    role,
	}
}

type User struct {
	Id      uuid.UUID
	Name    string
	Balance money.Money
	Code    Usercode
	Role    userssapi.UserRole
}

func UserFrom(id uuid.UUID, name string, balance money.Money, usercode Usercode, role userssapi.UserRole) User {
	return User{
		Id:      id,
		Name:    name,
		Balance: balance,
		Code:    usercode,
		Role:    role,
	}
}

type Transaction struct {
	Id     uuid.UUID
	UserID uuid.UUID
	Amount money.Money
}

func NewTransaction(userID uuid.UUID, amount money.Money) Transaction {
	return Transaction{
		Id:     uuid.New(),
		UserID: userID,
		Amount: amount,
	}
}

func TranscationFrom(id uuid.UUID, userId uuid.UUID, amount money.Money) Transaction {
	return Transaction{
		Id:     id,
		UserID: userId,
		Amount: amount,
	}
}
