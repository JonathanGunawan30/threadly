package repository_impl

import (
	"context"
	"database/sql"
	errors "jonathangunawan30/threadly/internal/error"
	"jonathangunawan30/threadly/internal/model"
	"jonathangunawan30/threadly/internal/repository"

	"github.com/sirupsen/logrus"
)

type CommentRepositoryImpl struct {
	log *logrus.Logger
}

func NewCommentRepository(log *logrus.Logger) repository.CommentRepository {
	return &CommentRepositoryImpl{log: log}
}

func (c *CommentRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, comment *model.Comment) (*model.Comment, error) {
	query := "INSERT INTO comments (user_id, post_id, comment) VALUES (?,?,?)"

	result, err := tx.ExecContext(ctx, query, comment.UserID, comment.PostID, comment.Comment)
	if err != nil {
		c.log.Errorf("failed to exec context: %v", err)
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		c.log.Errorf("failed to get last insert id: %v", err)
		return nil, err
	}

	comment.ID = int(id)

	return comment, nil
}

func (c *CommentRepositoryImpl) GetAll(ctx context.Context, tx *sql.Tx) ([]*model.Comment, error) {
	query := "SELECT id, user_id, post_id, comment FROM comments"

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		c.log.Errorf("failed to query: %v", err)
		return nil, err
	}
	defer rows.Close()

	var comments []*model.Comment
	for rows.Next() {
		comment := model.Comment{}
		err = rows.Scan(&comment.ID, &comment.UserID, &comment.PostID, &comment.Comment)
		if err != nil {
			c.log.Errorf("failed to scan a row: %v", err)
			return nil, err
		}
		comments = append(comments, &comment)
	}

	return comments, nil
}

func (c *CommentRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, commentID int) error {
	query := "DELETE FROM comments WHERE id = ?"

	result, err := tx.ExecContext(ctx, query, commentID)
	if err != nil {
		c.log.Errorf("failed to exec context: %v", err)
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		c.log.Errorf("failed to get rows affected: %v", err)
		return err
	}

	if affected == 0 {
		return errors.CommentNotFound
	}

	return nil
}
