package model

type StandardResponse struct {
	Data  interface{} `json:"data,omitempty"`
	Error *ErrorDetail `json:"error,omitempty"`
}

type ErrorDetail struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type AppError struct {
	HTTPStatusCode int
	BusinessCode   int
	Message        string
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(httpStatus int, businessCode int, message string) *AppError {
	return &AppError{
		HTTPStatusCode: httpStatus,
		BusinessCode:   businessCode,
		Message:        message,
	}
}

var (
	ErrBadRequest      = NewAppError(400, 1001, "Bad request")
	ErrNotFound        = NewAppError(404, 1002, "Resource not found")
	ErrInternalServer  = NewAppError(500, 1003, "Internal server error")
	ErrDirectoryNotFound = NewAppError(404, 1004, "Directory not found")
)
