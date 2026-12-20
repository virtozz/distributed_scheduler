package domain

import "errors"

var (
	ErrTaskNotFound            = errors.New("задание не найдено")
	ErrDuplicateIdempotencyKey = errors.New("ключ идемпотентности уже существует")
	ErrTaskNotPending          = errors.New("задание не статусе 'Ожидание'")
	ErrValidation              = errors.New("ошибка валидации задания")
)
