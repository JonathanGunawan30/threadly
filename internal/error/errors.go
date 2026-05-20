package errors

import "errors"

var (
	PostNotFound          = errors.New("post not found")
	CommentNotFound       = errors.New("comment not found")
	ErrValidation         = errors.New("validation error")
	ErrEmailAlreadyExists = errors.New("email already exists")
)
