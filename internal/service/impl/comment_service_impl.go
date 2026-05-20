package impl

import (
	"context"
	"database/sql"
	"jonathangunawan30/threadly/internal/entity/converter"
	"jonathangunawan30/threadly/internal/entity/request"
	"jonathangunawan30/threadly/internal/entity/response"
	"jonathangunawan30/threadly/internal/helper"
	"jonathangunawan30/threadly/internal/model"
	"jonathangunawan30/threadly/internal/repository"
	"jonathangunawan30/threadly/internal/service"

	"github.com/sirupsen/logrus"
)

type CommentServiceImpl struct {
	log               *logrus.Logger
	db                *sql.DB
	commentRepository repository.CommentRepository
}

func NewCommentService(log *logrus.Logger, db *sql.DB, commentRepository repository.CommentRepository) service.CommentService {
	return &CommentServiceImpl{log: log, db: db, commentRepository: commentRepository}
}

func (c *CommentServiceImpl) Create(ctx context.Context, request *request.CommentCreateRequest) (*response.CommentResponse, error) {
	tx, err := c.db.Begin()
	if err != nil {
		c.log.Errorf("failed to begin db tx: %v", err)
		return nil, err
	}
	defer helper.CommitOrRollback(tx, &err)

	comment := &model.Comment{
		UserID:  request.UserID,
		PostID:  request.PostID,
		Comment: request.Comment,
	}

	comment, err = c.commentRepository.Save(ctx, tx, comment)
	if err != nil {
		return nil, err
	}

	return converter.ToCommentResponse(comment), nil
}

func (c *CommentServiceImpl) GetAll(ctx context.Context) ([]*response.CommentResponse, error) {
	tx, err := c.db.Begin()
	if err != nil {
		c.log.Errorf("failed to begin db tx: %v", err)
		return nil, err
	}
	defer helper.CommitOrRollback(tx, &err)

	comments, err := c.commentRepository.GetAll(ctx, tx)
	if err != nil {
		return nil, err
	}

	return converter.ToCommentResponses(comments), nil
}

func (c *CommentServiceImpl) Delete(ctx context.Context, commentID int) error {
	tx, err := c.db.Begin()
	if err != nil {
		c.log.Errorf("failed to begin db tx: %v", err)
		return err
	}
	defer helper.CommitOrRollback(tx, &err)

	return c.commentRepository.Delete(ctx, tx, commentID)
}
