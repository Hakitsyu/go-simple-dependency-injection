package di

import (
	"errors"
	"fmt"
)

var (
	ErrNotRegistered   = errors.New("no registration found")
	ErrUnknownLifetime = errors.New("unknown lifetime")
)

type ResolutionError struct {
	Identifier RegistryIdentifier
	Reason     error
}

func (e *ResolutionError) Error() string {
	return fmt.Sprintf("di: %s: %s", e.Reason, e.Identifier)
}

func (e *ResolutionError) Unwrap() error {
	return e.Reason
}
