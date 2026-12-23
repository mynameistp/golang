package apperr

import (
	"fmt"
	"net/http"
)

type Error struct {
	Status  int    // HTTP 状态码
	Message string //返回客户端信息
	Err     error  // 内部原始错误，只写日志不返回客户端
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *Error) Unwrap() error { return e.Err }

func New(status int, message string, err error) *Error {
	return &Error{
		Status:  status,
		Message: message,
		Err:     err,
	}
}

// 错误请求
func BadRequest(msg string) *Error { return New(http.StatusBadRequest, msg, nil) }

// 未授权错误
func Unauthorized(msg string) *Error { return New(http.StatusUnauthorized, msg, nil) }

// 无权限访问
func Forbidden(msg string) *Error { return New(http.StatusForbidden, msg, nil) }

// 请求不存在
func NotFound(msg string) *Error { return New(http.StatusNotFound, msg, nil) }

// 请求于当前状态冲突（例如并发执行状态一致性等错误）
func Conflict(msg string) *Error { return New(http.StatusConflict, msg, nil) }

// 内部错误
func Internal(err error) *Error {
	return New(http.StatusInternalServerError, "internal server error", err)
}
