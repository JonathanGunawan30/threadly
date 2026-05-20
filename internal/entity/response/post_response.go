package response

type PostResponse struct {
	ID       int                `json:"id"`
	UserID   int                `json:"user_id"`
	Caption  string             `json:"caption"`
	Comments []*CommentResponse `json:"comments,omitempty"`
}
