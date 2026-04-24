package exceptions

const (
	UserAlreadyExistsError  = "user_already_exists"
	InvalidCredentialsError = "invalid_credentials"
	InvalidTokenError       = "invalid_token"
	UserNotFoundError       = "user_not_found"
	LoginError              = "login_error"
)

type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	StatusCode int    `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(message, code string, statusCode int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
	}
}

func NewUserAlreadyExistsError(message string) *AppError {
	return NewAppError(message, UserAlreadyExistsError, 409)
}

func NewInvalidCredentialsError(message string) *AppError {
	return NewAppError(message, InvalidCredentialsError, 401)
}

func NewInvalidTokenError(message string) *AppError {
	return NewAppError(message, InvalidTokenError, 401)
}

func NewUserNotFoundError(message string) *AppError {
	return NewAppError(message, UserNotFoundError, 401)
}

func NewLoginError(message string) *AppError {
	return NewAppError(message, LoginError, 401)
}

type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code,omitempty"`
}

func newErrorResponse(err error) ErrorResponse {
	if appErr, ok := err.(*AppError); ok {
		return ErrorResponse{
			Error: appErr.Message,
			Code:  appErr.Code,
		}
	}
	return ErrorResponse{
		Error: "internal server error",
		Code:  "internal_error",
	}
}

func HandleError(err error) (int, ErrorResponse) {
	if appErr, ok := err.(*AppError); ok {
		return appErr.StatusCode, newErrorResponse(err)
	}
	return 500, newErrorResponse(err)
}

func HandleErrorWithMessage(message string, code string, statusCode int) (int, ErrorResponse) {
	return statusCode, ErrorResponse{
		Error: message,
		Code:  code,
	}
}

var (
	ErrUserAlreadyExists  = NewUserAlreadyExistsError("User with this phone number already exists")
	ErrInvalidCredentials = NewInvalidCredentialsError("Incorrect phone number or password")
	ErrInvalidToken       = NewInvalidTokenError("Invalid token")
	ErrUserNotFound       = NewUserNotFoundError("User not found")
	ErrLoginError         = NewLoginError("Login error")
)
