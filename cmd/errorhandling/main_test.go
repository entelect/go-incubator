package main

import (
	"errors"
	"testing"
)

// Example 7: dynamic errors
func Test_Authenticate(t *testing.T) {
	t.Run("with incorrect username and password, should return ErrNoRows error", func(t *testing.T) {
		username := "user"
		password := "wrong_password"

		authed, err := Authenticate(username, password)
		if authed {
			t.Error("authenticated true when expecting false")
		}
		var errNoRows ErrNoRows
		if errors.As(err, &errNoRows) {
			if errNoRows.Query != "some sql query that had no rows" {
				t.Errorf("expected error to be '%s' but was %s", "some sql query that had no rows", errNoRows.Query)
			}
		} else {
			t.Error("expected error 'ErrNoRows' but was not found in error chain")
		}
	})

	t.Run("with correct username but incorrect password, should return ErrIncorrectPassword", func(t *testing.T) {
		username := "admin"
		password := "correct_password"

		authed, err := Authenticate(username, password)
		if authed {
			t.Error("authenticated true when expecting false")
		}
		var errIncorrectPassword ErrIncorrectPassword
		if errors.As(err, &errIncorrectPassword) {
			if errIncorrectPassword.Username != username {
				t.Errorf("expected error to contain users username %s but was %s", username, errIncorrectPassword.Username)
			}
		} else {
			t.Error("expected error 'ErrIncorrectPassword' but was not found in error chain")
		}
	})

	t.Run("with correct username and password, should return no error and authenticated as true", func(t *testing.T) {
		username := "admin"
		password := "password"

		authed, err := Authenticate(username, password)
		if !authed {
			t.Error("expected authed to be true but was false")
		}

		if err != nil {
			t.Errorf("expected error to be nil but was %s", err.Error())
		}
	})
}

// Example 8: multiple errors in chain
func Test_MultipleErrorsInChain(t *testing.T) {
	err := MultipleErrorsInChain()

	if !errors.Is(err, ErrSomeSentinel) {
		t.Errorf("expected error to be %s but was not found", ErrSomeSentinel)
	}

	if !errors.Is(err, ErrIncorrectPassword{Username: "admin"}) {
		t.Errorf("expected error to be %s but was not found", ErrIncorrectPassword{Username: "admin"})
	}
}
