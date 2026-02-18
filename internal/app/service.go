package app

import (
	"context"
	"log/slog"

	"github.com/byu-oit/golib/data/dbms/postgres"
)

type User struct {
	ID   string
	Name string
}

type UserService struct {
	db *postgres.DB
}

func NewUserService(db *postgres.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) Save(ctx context.Context, user User) error {
	// TODO: persist to the database.
	slog.Info("save user", slog.String("id", user.ID))
	return nil
}
