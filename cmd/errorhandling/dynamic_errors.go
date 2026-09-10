package main

import "fmt"

type ErrNoRows struct {
	Query string
}

// Error implements [error].
func (e ErrNoRows) Error() string {
	return fmt.Sprintf("the following query could not find any rows %s", e.Query)
}

var _ error = ErrNoRows{} // ensurens that the struct ErrCustomError implements the error interface

type ErrIncorrectPassword struct {
	Username string
}

// Error implements [error].
func (e ErrIncorrectPassword) Error() string {
	return fmt.Sprintf("incorrect password used for username %s", e.Username)
}

var _ error = ErrIncorrectPassword{}
