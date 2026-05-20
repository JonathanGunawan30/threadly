package repository

import (
	"context"
	"database/sql"
	"jonathangunawan30/threadly/internal/model"
)

type UserRepository interface {
	Save(ctx context.Context, tx *sql.Tx, user *model.User) (*model.User, error)
	GetAll(ctx context.Context, tx *sql.Tx) ([]*model.User, error)
	FindByEmail(ctx context.Context, tx *sql.Tx, email string) (*model.User, error)
}
