package request

type PostCreateRequest struct {
	UserID  int    `json:"user_id" validate:"required"`
	Caption string `json:"caption" validate:"required"`
}
