package converter

import (
	"jonathangunawan30/threadly/internal/entity/response"
	"jonathangunawan30/threadly/internal/model"
)

func ToPostResponse(post *model.Post) *response.PostResponse {
	return &response.PostResponse{
		ID:      post.ID,
		UserID:  post.UserID,
		Caption: post.Caption,
		Comments: ToCommentResponses(post.Comment),
	}
}

func ToPostResponses(posts []*model.Post) []*response.PostResponse {
	var postResponse []*response.PostResponse
	for _, value := range posts {
		postResponse = append(postResponse, ToPostResponse(value))
	}
	return postResponse
}
