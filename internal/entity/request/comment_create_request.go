package request

type CommentCreateRequest struct {
	UserID  int    `json:"user_id" validate:"required"`
	PostID  int    `json:"post_id" validate:"required"`
	Comment string `json:"comment" validate:"required"`
}
