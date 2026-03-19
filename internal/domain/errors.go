package domain

import "errors"

var (
	ErrNotFound       = errors.New("не найден")
	ErrAlreadyExists  = errors.New("уже существует")
	ErrForbidden      = errors.New("запрещено")
	ErrInvalidInput   = errors.New("неверные данные")
	ErrDuplicateEvent = errors.New("дубликат события")
)
