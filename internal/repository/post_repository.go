package repository

import (
	"context"
	"database/sql"
	"jonathangunawan30/threadly/internal/model"
)

type PostRepository interface {
	Save(ctx context.Context, tx *sql.Tx, post *model.Post) (*model.Post, error)
	GetAll(ctx context.Context, tx *sql.Tx) ([]*model.Post, error)
	GetDetail(ctx context.Context, tx *sql.Tx, postID int) (*model.Post, error)
	Update(ctx context.Context, tx *sql.Tx, post *model.Post) (*model.Post, error)
	Delete(ctx context.Context, tx *sql.Tx, postID int) error
}
