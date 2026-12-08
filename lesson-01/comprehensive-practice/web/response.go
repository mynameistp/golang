package web

import (
	"encoding/json"
	"io"
	"net/http"
)

// WriteError 写出统一的 JSON 错误响应。
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, ErrorResponse{Code: code, Message: message})
}

// WriteJSON 写出 JSON 响应。
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	// 响应头已经发出去了，编码失败只能放弃，不能再改状态码。
	_ = json.NewEncoder(w).Encode(v)
}

// ErrorResponse 是统一的 JSON 错误响应体。
type ErrorResponse struct {
	// Code 是机器可读的错误码。
	Code string `json:"code"`
	// Message 是人类可读的错误描述。
	Message string `json:"message"`
}

// DecodeJSON 解析请求体。请求体非法时写出 400 响应并返回 false。
//
// 用 DisallowUnknownFields 让拼错的字段名立刻暴露，而不是被静默忽略。
func DecodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20)) // 限制请求体大小，避免被撑爆
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid_body", "请求体不是合法 JSON: "+err.Error())
		return false
	}
	return true
}
