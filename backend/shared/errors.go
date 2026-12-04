package shared

import "errors"

type Kind int

const (
	KindInvalid Kind = iota + 1
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindConflict
)

type Error struct {
	Kind    Kind
	Message string
}

func (e *Error) Error() string { return e.Message }

func Invalid(msg string) *Error      { return &Error{KindInvalid, msg} }
func Unauthorized(msg string) *Error { return &Error{KindUnauthorized, msg} }
func Forbidden(msg string) *Error    { return &Error{KindForbidden, msg} }
func NotFound(msg string) *Error     { return &Error{KindNotFound, msg} }
func Conflict(msg string) *Error     { return &Error{KindConflict, msg} }

func IsKind(err error, kind Kind) bool {
	var appErr *Error
	return errors.As(err, &appErr) && appErr.Kind == kind
}
