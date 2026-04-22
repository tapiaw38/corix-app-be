package errors

import (
	"context"
	"encoding/json"
	"log"

	"github.com/tapiaw38/coren-app-be/internal/platform/errors/mappings"
)

type ApplicationError interface {
	InternalCode() string
	StatusCode() int
	Message() string
	OriginalMessage() string
	IsBasedOn(mappings.ErrorDetails) bool
	Log(context.Context)
	json.Marshaler
	error
}

type applicationError struct {
	errorDetails    mappings.ErrorDetails
	originalMessage string
}

func (e *applicationError) InternalCode() string                   { return e.errorDetails.InternalCode }
func (e *applicationError) StatusCode() int                        { return e.errorDetails.StatusCode }
func (e *applicationError) Message() string                        { return e.errorDetails.Message }
func (e *applicationError) OriginalMessage() string                { return e.originalMessage }
func (e *applicationError) Error() string                          { return e.errorDetails.Message }
func (e *applicationError) IsBasedOn(d mappings.ErrorDetails) bool { return e.errorDetails == d }

func (e *applicationError) Log(_ context.Context) {
	log.Printf("[ERROR] code=%s message=%s original=%s", e.InternalCode(), e.Message(), e.originalMessage)
}

func (e *applicationError) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}{
		Code:    e.InternalCode(),
		Message: e.Message(),
	})
}

func NewApplicationError(code mappings.ErrorDetails, originalError error) ApplicationError {
	var msg string
	if originalError != nil {
		msg = originalError.Error()
	}
	return &applicationError{code, msg}
}
