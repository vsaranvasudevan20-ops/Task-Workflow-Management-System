package services

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"taskmanager/internal/constants"
)

var (
	ErrInvalid       = errors.New(constants.ErrorInvalidInput)
	ErrRequiredField = errors.New(constants.ErrorRequiredFieldMissing)
	ErrUnauthorized  = errors.New(constants.ErrorUnauthorized)
	ErrForbidden     = errors.New(constants.ErrorForbidden)
	ErrNotFound      = errors.New(constants.ErrorResourceNotFound)
	ErrConflict      = errors.New(constants.ErrorResourceConflict)
)

func requiredString(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: %s", ErrRequiredField, fmt.Sprintf(constants.ErrorFieldRequiredFormat, field))
	}
	return nil
}

func requiredUint(field string, value uint) error {
	if value == 0 {
		return fmt.Errorf("%w: %s", ErrRequiredField, fmt.Sprintf(constants.ErrorFieldRequiredFormat, field))
	}
	return nil
}

func logServiceError(service, method string, err error) error {
	if err != nil {
		log.Printf("%s service=%s method=%s error=%v", constants.LogServiceFailure, service, method, err)
	}
	return err
}

func logServiceResult[T any](service, method string, result T, err error) (T, error) {
	if err != nil {
		log.Printf("%s service=%s method=%s error=%v", constants.LogServiceFailure, service, method, err)
	}
	return result, err
}
