package service

import (
	"context"
	"jonathangunawan30/threadly/internal/entity/request"
	"jonathangunawan30/threadly/internal/entity/response"
)

type CommentService interface {
	Create(ctx context.Context, request *request.CommentCreateRequest) (*response.CommentResponse, error)
	GetAll(ctx context.Context) ([]*response.CommentResponse, error)
	Delete(ctx context.Context, commentID int) error
}
