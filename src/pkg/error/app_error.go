package error

import "net/http"

type LoginError string

// Error for complying the error interface
func (e LoginError) Error() string {
	return string(e)
}

// ErrCode will return the error code based on the error data type
func (e LoginError) ErrCode() string {
	return "ALREADY_LOGGED_IN"
}

// StatusCode will return the HTTP status code based on the error data type
func (e LoginError) StatusCode() int {
	return http.StatusBadRequest
}

type AuthError string

func (err AuthError) Error() string {
	return string(err)
}

// ErrCode will return the error code based on the error data type
func (err AuthError) ErrCode() string {
	return "AUTHENTICATION_ERROR"
}

// StatusCode will return the HTTP status code based on the error data type
func (err AuthError) StatusCode() int {
	return http.StatusUnauthorized
}

type qrChannelError string

func (err qrChannelError) Error() string {
	return string(err)
}

// ErrCode will return the error code based on the error data type
func (err qrChannelError) ErrCode() string {
	return "QR_CHANNEL_ERROR"
}

// StatusCode will return the HTTP status code based on the error data type
func (err qrChannelError) StatusCode() int {
	return http.StatusInternalServerError
}

type sessionSavedError string

func (err sessionSavedError) Error() string {
	return string(err)
}

// ErrCode will return the error code based on the error data type
func (err sessionSavedError) ErrCode() string {
	return "SESSION_SAVED_ERROR"
}

// StatusCode will return the HTTP status code based on the error data type
func (err sessionSavedError) StatusCode() int {
	return http.StatusInternalServerError
}

type notFoundError string

func (err notFoundError) Error() string {
	return string(err)
}

// ErrCode will return the error code based on the error data type
func (err notFoundError) ErrCode() string {
	return "NOT_FOUND"
}

// StatusCode will return the HTTP status code based on the error data type
func (err notFoundError) StatusCode() int {
	return http.StatusNotFound
}

type forbiddenError string

func (err forbiddenError) Error() string {
	return string(err)
}

func (err forbiddenError) ErrCode() string {
	return "FORBIDDEN"
}

func (err forbiddenError) StatusCode() int {
	return http.StatusForbidden
}

type goneError string

func (err goneError) Error() string {
	return string(err)
}

func (err goneError) ErrCode() string {
	return "GONE"
}

func (err goneError) StatusCode() int {
	return http.StatusGone
}

type unprocessableEntityError string

func (err unprocessableEntityError) Error() string {
	return string(err)
}

func (err unprocessableEntityError) ErrCode() string {
	return "UNPROCESSABLE_ENTITY"
}

func (err unprocessableEntityError) StatusCode() int {
	return http.StatusUnprocessableEntity
}

func NotFound(message string) GenericError {
	return notFoundError(message)
}

func Forbidden(message string) GenericError {
	return forbiddenError(message)
}

func Gone(message string) GenericError {
	return goneError(message)
}

func UnprocessableEntity(message string) GenericError {
	return unprocessableEntityError(message)
}

var (
	ErrAlreadyLoggedIn       = LoginError("you are already logged in.")
	ErrNotConnected          = AuthError("you are not connect to services server, please reconnect")
	ErrNotLoggedIn           = AuthError("you are not logged in")
	ErrReconnect             = AuthError("reconnect error")
	ErrQrChannel             = qrChannelError("QR channel error")
	ErrSessionSaved          = sessionSavedError("your session have been saved, please wait to connect 2 second and refresh again")
	ErrDeviceNotFound        = notFoundError("device not found")
	ErrScheduledSendNotFound = notFoundError("scheduled send not found")
)
