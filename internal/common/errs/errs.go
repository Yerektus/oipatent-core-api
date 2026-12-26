package errs

import "errors"

var (
	ErrNotFound                = errors.New("not found")
	ErrAlreadyExists           = errors.New("already exists")
	ErrInvalidInput            = errors.New("invalid input")
	ErrForbidden               = errors.New("forbidden")
	ErrInvalidCredentials      = errors.New("invalid username or password")
	ErrInvalidToken            = errors.New("invalid token")
	ErrInvalidStatusTransition = errors.New("status change is not allowed from the current status")
	ErrNotEditable             = errors.New("ip object can only be changed in draft status")
	ErrCommentRequired         = errors.New("comment is required for this status change")
)
