package converter

import (
	"jonathangunawan30/threadly/internal/entity/response"
	"jonathangunawan30/threadly/internal/model"
)

func ToUserResponse(user *model.User) *response.UserResponse {
	return &response.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}
}

func ToUserResponses(users []*model.User) []*response.UserResponse {
	var userResponse []*response.UserResponse
	for _, value := range users {
		userResponse = append(userResponse, ToUserResponse(value))
	}
	return userResponse
}
