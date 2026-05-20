package service

import (
	"context"
	"jonathangunawan30/threadly/internal/entity/request"
	"jonathangunawan30/threadly/internal/entity/response"
)

type UserService interface {
	Register(ctx context.Context, request *request.UserRegisterRequest) (*response.UserResponse, error)
	GetAll(ctx context.Context) ([]*response.UserResponse, error)
}
