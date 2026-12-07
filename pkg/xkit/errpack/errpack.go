package errpack

import (
	"errors"
	"fmt"
)

var (
	_ error = new(Error)
)

type (
	Error struct {
		msg  string
		prev error
		typ  Type
		args []any
	}

	Type struct {
		val string
	}

	Opt func(*Error)
)

var (
	TypeUnknown      = Type{"unknown"}
	TypeDomain       = Type{"domain"}
	TypeInfra        = Type{"infra"}
	TypeBootstrap    = Type{"bootstrap"}
	TypeUnauthorized = Type{"unauthorized"}
	TypeForbidden    = Type{"forbidden"}
	TypeUnreachable  = Type{"unreachable"}
	TypeNotFound     = Type{"not_found"}
	TypeConflict     = Type{"conflict"}
	TypeBadRequest   = Type{"bad_request"}
)

func New(msg string, opts ...Opt) *Error {
	err := &Error{
		msg: msg,
		typ: TypeUnknown,
	}

	for _, apply := range opts {
		if apply != nil {
			apply(err)
		}
	}

	return err
}

// Wrap wraps err into an *Error. It returns error rather than *Error, so that
// a nil input stays a nil error instead of becoming a typed nil.
func Wrap(err error, msg string, opts ...Opt) error {
	if err == nil {
		return nil
	}

	return New(msg, append(opts, WithPrev(err))...)
}

// Error returns the message followed by the wrapped cause, if any.
func (e *Error) Error() string {
	if e.prev == nil {
		return e.msg
	}

	return e.msg + ": " + e.prev.Error()
}

// Message returns the message without the wrapped cause, so it is safe to show
// to API clients.
func (e *Error) Message() string {
	return e.msg
}

func (e *Error) Type() Type {
	return e.typ
}

func (e *Error) Wrap(prev error) *Error {
	res := *e
	res.prev = prev
	return &res
}

func (e *Error) Unwrap() error {
	return e.prev
}

func (e *Error) Is(err error) bool {
	var perr = new(Error)
	return errors.As(err, &perr) && perr.typ == e.typ && perr.msg == e.msg
}

func (e *Error) EqHead(err error) bool {
	if err, ok := (err).(*Error); ok {
		return e.msg == err.msg && e.typ == err.typ
	}

	return false
}

func withType(typ Type) Opt {
	return func(err *Error) {
		err.typ = typ
	}
}

func Domain() Opt {
	return withType(TypeDomain)
}

func Infra() Opt {
	return withType(TypeInfra)
}

func Bootstrap() Opt {
	return withType(TypeBootstrap)
}

func Forbidden() Opt {
	return withType(TypeForbidden)
}

func Unauthorized() Opt {
	return withType(TypeUnauthorized)
}

func Unreachable() Opt {
	return withType(TypeUnreachable)
}

func NotFound() Opt {
	return withType(TypeNotFound)
}

func Conflict() Opt {
	return withType(TypeConflict)
}

func BadRequest() Opt {
	return withType(TypeBadRequest)
}

func WithPrev(prev error) Opt {
	return func(err *Error) {
		err.prev = prev
	}
}

func NewDomainf(msg string, args ...any) *Error {
	return New(
		fmt.Sprintf(msg, args...),
		Domain(),
	)
}

func WrapDomainf(err error, msg string, args ...any) error {
	return Wrap(
		err,
		fmt.Sprintf(msg, args...),
		Domain(),
	)
}
