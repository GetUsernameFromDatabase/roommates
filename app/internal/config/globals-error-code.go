package config

//lint:file-ignore ST1003 goal is to ignore underscore issues

import "errors"

type ErrorCode string

const (
	EC_InternalError ErrorCode = "INTERNAL_ERROR"
)

func (c ErrorCode) String() string {
	return string(c)
}

var (
	ErrorInvalidCredential    = errors.New("invalid credentials")
	ErrorAccountAlreadyExists = errors.New("account already exists")
	// also used when the thing exists but the user is not allowed to know that
	ErrorNotFound      = errors.New("not found")
	ErrorForbidden     = errors.New("forbidden")
	ErrorInviteInvalid = errors.New("invite is invalid or expired")
	// the only owner cannot leave while other members remain
	ErrorLastOwner = errors.New("last owner cannot leave")
	// unknown, expired or already used email token
	ErrorTokenInvalid     = errors.New("token is invalid or expired")
	ErrorEmailNotVerified = errors.New("email is not verified")
	// a form value that fails validation in a service
	ErrorInvalidInput = errors.New("invalid input")
	ErrorFileTooLarge = errors.New("file is too large")
	// a file that is not an image where only images go
	ErrorNotImage = errors.New("file is not an image")
	// more files in one request than allowed
	ErrorTooManyFiles = errors.New("too many files")
	// someone still owes the member or the member owes someone
	ErrorBalanceNotZero = errors.New("balance is not zero")
)
