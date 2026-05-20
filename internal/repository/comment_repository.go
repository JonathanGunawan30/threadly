package repository

import (
	"context"
	"database/sql"
	"jonathangunawan30/threadly/internal/model"
)

type CommentRepository interface {
	Save(ctx context.Context, tx *sql.Tx, comment *model.Comment) (*model.Comment, error)
	GetAll(ctx context.Context, tx *sql.Tx) ([]*model.Comment, error)
	Delete(ctx context.Context, tx *sql.Tx, commentID int) error
}
