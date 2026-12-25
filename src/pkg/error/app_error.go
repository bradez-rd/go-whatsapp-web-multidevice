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

// A valid API credential can select a slot that is offline or still unpaired.
type DeviceStateError string

func (err DeviceStateError) Error() string   { return string(err) }
func (err DeviceStateError) ErrCode() string { return "DEVICE_NOT_READY" }
func (err DeviceStateError) StatusCode() int { return http.StatusConflict }

type DeviceAlreadyExistsError string

func (err DeviceAlreadyExistsError) Error() string   { return string(err) }
func (err DeviceAlreadyExistsError) ErrCode() string { return "DEVICE_ALREADY_EXISTS" }
func (err DeviceAlreadyExistsError) StatusCode() int { return http.StatusConflict }

type CallStateError string

func (err CallStateError) Error() string   { return string(err) }
func (err CallStateError) ErrCode() string { return "CALL_STATE_CONFLICT" }
func (err CallStateError) StatusCode() int { return http.StatusConflict }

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

// IdempotencyKeyReusedError reports an Idempotency-Key already used for a send to
// another recipient, which would otherwise silently drop the second message.
type IdempotencyKeyReusedError string

func (err IdempotencyKeyReusedError) Error() string {
	return string(err)
}

// ErrCode will return the error code based on the error data type
func (err IdempotencyKeyReusedError) ErrCode() string {
	return "IDEMPOTENCY_KEY_REUSED"
}

// StatusCode will return the HTTP status code based on the error data type
func (err IdempotencyKeyReusedError) StatusCode() int {
	return http.StatusConflict
}

var (
	ErrAlreadyLoggedIn       = LoginError("you are already logged in.")
	ErrNotConnected          = DeviceStateError("WhatsApp is disconnected, please reconnect")
	ErrNotLoggedIn           = DeviceStateError("WhatsApp is not logged in")
	ErrReconnect             = DeviceStateError("could not connect to WhatsApp")
	ErrQrChannel             = qrChannelError("QR channel error")
	ErrSessionSaved          = sessionSavedError("your session have been saved, please wait to connect 2 second and refresh again")
	ErrDeviceNotFound        = notFoundError("device not found")
	ErrCallNotFound          = notFoundError("no matching call on this device")
	ErrBlastNotFound         = notFoundError("blast not found")
	ErrScheduledSendNotFound = notFoundError("scheduled send not found")
	ErrLabelNotFound         = notFoundError("label not found")
	ErrLIDNotFound           = notFoundError("no LID and phone number pair is known for this contact")
)
