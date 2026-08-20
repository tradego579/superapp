// Package types 是从 photo-api 和 admin-api 两份重复的 common/types 合并而来的
// 统一响应结构。字段是两边的并集：保留 photo-api 的 Msg（兼容旧客户端双写）和
// admin-api 的 ErrorMessage 辅助函数，行为对两边都不是破坏性变更。
package types

const (
	CodeSuccess      = 0
	CodeBadRequest   = 400
	CodeUnauthorized = 401
	CodeForbidden    = 403
	CodeNotFound     = 404
	CodeServerError  = 500
)

// Resp 统一响应；Msg 与 Message 双写，兼容历史客户端。
type Resp struct {
	Code    int         `json:"code"`
	Msg     string      `json:"msg,omitempty"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(data interface{}) *Resp {
	return &Resp{Code: CodeSuccess, Msg: "ok", Message: "ok", Data: data}
}

func Error(code int, message string) *Resp {
	return &Resp{Code: code, Msg: message, Message: message}
}

// ErrorMessage 是 admin-api 里用到的简写：默认按服务端错误处理。
func ErrorMessage(message string) *Resp {
	return Error(CodeServerError, message)
}
