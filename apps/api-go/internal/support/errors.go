package support

import "github.com/wjh4sg/go-react-realworld/apps/api-go/internal/domain"

type AppError struct {
	Status int
	Body   domain.ErrorsEnvelope
}

func (e *AppError) Error() string {
	return "application error"
}

func NewValidationError(field, message string) *AppError {
	return &AppError{
		Status: 422,
		Body: domain.ErrorsEnvelope{
			Errors: map[string][]string{
				field: {message},
			},
		},
	}
}

func NewErrors(status int, errors map[string][]string) *AppError {
	return &AppError{
		Status: status,
		Body: domain.ErrorsEnvelope{Errors: errors},
	}
}

func NewBodyError(status int, message string) *AppError {
	return NewErrors(status, map[string][]string{"body": {message}})
}
