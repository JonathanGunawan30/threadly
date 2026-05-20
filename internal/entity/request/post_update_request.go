package request

type PostUpdateRequest struct {
	ID      int    `json:"id" validate:"required"`
	Caption string `json:"caption" validate:"required"`
}
