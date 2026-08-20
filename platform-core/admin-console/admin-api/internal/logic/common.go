package logic

import (
	"errors"

	"gorm.io/gorm"
)

type LogicError struct {
	Code    int
	Message string
}

func (e *LogicError) Error() string {
	return e.Message
}

func NewLogicError(code int, msg string) *LogicError {
	return &LogicError{Code: code, Message: msg}
}

var ErrNotFound = errors.New("record not found")

func IsNotFound(err error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, ErrNotFound)
}
