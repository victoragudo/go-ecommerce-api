package errors

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound      = errors.New("resource not found")
	ErrDatabase      = errors.New("database error")
	ErrAlreadyExists = errors.New("resource already exists")
)

type AppError struct {
	Err     error
	Message string
	Code    string
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Err.Error()
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewNotFoundError(message string) *AppError {
	return &AppError{
		Err:     ErrNotFound,
		Message: message,
		Code:    "NOT_FOUND",
	}
}

func NewDatabaseError(message string, err error) *AppError {
	return &AppError{
		Err:     fmt.Errorf("%w: %v", ErrDatabase, err),
		Message: message,
		Code:    "DATABASE_ERROR",
	}
}

func NewAlreadyExistsError(message string) *AppError {
	return &AppError{
		Err:     ErrAlreadyExists,
		Message: message,
		Code:    "ALREADY_EXISTS",
	}
}

func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}

func IsDatabase(err error) bool {
	return errors.Is(err, ErrDatabase)
}

func IsAlreadyExists(err error) bool {
	return errors.Is(err, ErrAlreadyExists)
}
