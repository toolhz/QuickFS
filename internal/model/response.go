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
	ErrBadRequest      = NewAppError(400, 1001, "请求错误")
	ErrNotFound        = NewAppError(404, 1002, "资源不存在")
	ErrInternalServer  = NewAppError(500, 1003, "服务器内部错误")
	ErrDirectoryNotFound = NewAppError(404, 1004, "目录不存在")
)
