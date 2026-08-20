package main

import "fmt"

type ErrCustom struct {
	Name string
}

// Error implements [error].
func (e ErrCustom) Error() string {
	return fmt.Sprintf("some custom error from a person named %s", e.Name)
}

var _ error = ErrCustom{} // ensurens that the struct ErrCustomError implements the error interface
