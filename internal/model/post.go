package model

type Post struct {
	ID      int
	UserID  int
	Caption string
	Comment []*Comment
}
