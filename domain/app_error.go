package domain

type AppError struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
	Cause   error  `json:"cause"`
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) StatusCode() int {
	return e.Code
}

func NewAppError(message string, code int) *AppError {
	return &AppError{
		Message: message,
		Code:    code,
	}
}

func NewAppErrorWithCause(message string, code int, cause error) *AppError {
	return &AppError{
		Message: message,
		Code:    code,
		Cause:   cause,
	}
}
