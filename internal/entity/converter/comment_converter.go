package converter

import (
	"jonathangunawan30/threadly/internal/entity/response"
	"jonathangunawan30/threadly/internal/model"
)

func ToCommentResponse(comment *model.Comment) *response.CommentResponse {
	return &response.CommentResponse{
		ID:      comment.ID,
		UserID:  comment.UserID,
		PostID:  comment.PostID,
		Comment: comment.Comment,
	}
}

func ToCommentResponses(comments []*model.Comment) []*response.CommentResponse {
	var result []*response.CommentResponse
	for _, c := range comments {
		result = append(result, ToCommentResponse(c))
	}
	return result
}
