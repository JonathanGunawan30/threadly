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

type PostServiceImpl struct {
	log            *logrus.Logger
	db             *sql.DB
	postRepository repository.PostRepository
}

func NewPostService(log *logrus.Logger, db *sql.DB, postRepository repository.PostRepository) service.PostService {
	return &PostServiceImpl{log: log, db: db, postRepository: postRepository}
}

func (p *PostServiceImpl) Create(ctx context.Context, request *request.PostCreateRequest) (*response.PostResponse, error) {
	tx, err := p.db.Begin()
	if err != nil {
		p.log.Errorf("failed to begin db tx: %v", err)
		return nil, err
	}
	defer helper.CommitOrRollback(tx, &err)

	post := &model.Post{
		UserID:  request.UserID,
		Caption: request.Caption,
	}

	post, err = p.postRepository.Save(ctx, tx, post)
	if err != nil {
		return nil, err
	}

	return converter.ToPostResponse(post), nil
}

func (p *PostServiceImpl) GetAll(ctx context.Context) ([]*response.PostResponse, error) {
	tx, err := p.db.Begin()
	if err != nil {
		p.log.Errorf("failed to begin db tx: %v", err)
		return nil, err
	}
	defer helper.CommitOrRollback(tx, &err)

	posts, err := p.postRepository.GetAll(ctx, tx)
	if err != nil {
		return nil, err
	}

	return converter.ToPostResponses(posts), nil
}

func (p *PostServiceImpl) GetDetail(ctx context.Context, postID int) (*response.PostResponse, error) {
	tx, err := p.db.Begin()
	if err != nil {
		p.log.Errorf("failed to begin db tx: %v", err)
		return nil, err
	}
	defer helper.CommitOrRollback(tx, &err)

	post, err := p.postRepository.GetDetail(ctx, tx, postID)
	if err != nil {
		return nil, err
	}

	return converter.ToPostResponse(post), nil
}

func (p *PostServiceImpl) Update(ctx context.Context, updateRequest *request.PostUpdateRequest) (*response.PostResponse, error) {
	tx, err := p.db.Begin()
	if err != nil {
		p.log.Errorf("failed to begin db tx: %v", err)
		return nil, err
	}
	defer helper.CommitOrRollback(tx, &err)

	post := &model.Post{
		ID:      updateRequest.ID,
		Caption: updateRequest.Caption,
	}

	post, err = p.postRepository.Update(ctx, tx, post)
	if err != nil {
		return nil, err
	}

	return converter.ToPostResponse(post), nil
}

func (p *PostServiceImpl) Delete(ctx context.Context, postID int) error {
	tx, err := p.db.Begin()
	if err != nil {
		p.log.Errorf("failed to begin db tx: %v", err)
		return err
	}
	defer helper.CommitOrRollback(tx, &err)

	return p.postRepository.Delete(ctx, tx, postID)
}
