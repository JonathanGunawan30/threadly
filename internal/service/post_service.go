package service

import (
	"context"
	"jonathangunawan30/threadly/internal/entity/request"
	"jonathangunawan30/threadly/internal/entity/response"
)

type PostService interface {
	Create(ctx context.Context, request *request.PostCreateRequest) (*response.PostResponse, error)
	GetAll(ctx context.Context) ([]*response.PostResponse, error)
	GetDetail(ctx context.Context, postID int) (*response.PostResponse, error)
	Update(ctx context.Context, updateRequest *request.PostUpdateRequest) (*response.PostResponse, error)
	Delete(ctx context.Context, postID int) error
}
