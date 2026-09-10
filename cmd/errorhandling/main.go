package main

import (
	"errors"
	"fmt"
	"log"
)

func main() {
	var err error
	// Example 1: Nothing special just a standard form of error handling
	err = FailingTask()
	if err != nil {
		log.Printf("Standard error: %v", err)
	}

	// Example 2: Bubbling up an error
	err = DependsOnFailingTask()
	if err != nil {
		log.Printf("Bubbled error: %s\n", err.Error())
	}

	// Example 3: Wrapping an error
	err = WrapsFailingTask()
	if err != nil {
		log.Printf("Wrapped error: %s\n", err.Error())
	}

	// Example 4: Joining errors
	err = JoinsFailingTask()
	if err != nil {
		log.Printf("Joined error: %s\n", err.Error())
	}

	// Example 5: Adding information to errors. NOT RECOMMENDED
	err = ErrWrapperArgNotRecommended("Kevin was here")
	if err != nil {
		log.Printf("Not recommended information added: %s\n", err.Error())
	}

	// Example 6: Matching sentinel errors
	err = FailingSentinelTask()
	if err != nil {
		if errors.Is(err, ErrSomeSentinel) {
			log.Printf("Matched on Some Sentinel Error: %s\n", err.Error())
		} else if errors.Is(err, ErrSomeOtherSentinel) {
			log.Printf("Matched on Some Other Sentinel Error: %s\n", err.Error())
		} else {
			log.Printf("No match on sentinel errors: %s\n", err.Error())
		}
	}

	// Example 7: in main_test.go
	// Example 8: in main_test.go
}

func FailingTask() error {
	return errors.New("some new error")
}

func DependsOnFailingTask() error {
	if err := FailingTask(); err != nil {
		return err
	}

	return nil
}

func WrapsFailingTask() error {
	if err := FailingTask(); err != nil {
		return fmt.Errorf("some extra information: %w", err)
	}

	return nil
}

func JoinsFailingTask() error {
	if err := FailingTask(); err != nil {
		return errors.Join(fmt.Errorf("some other error"), err)
	}

	return nil
}

func ErrWrapperArgNotRecommended(arg string) error {
	if err := FailingTask(); err != nil {
		return fmt.Errorf("some extra information (%s): %w", arg, err)
	}

	return nil
}

func FailingSentinelTask() error {
	return ErrSomeSentinel
}

func Authenticate(username, password string) (bool, error) {
	if username == "admin" {
		if password == "password" {
			return true, nil
		} else {
			return false, ErrIncorrectPassword{Username: username}
		}
	} else {
		return false, ErrNoRows{Query: "some sql query that had no rows"}
	}
}

func MultipleErrorsInChain() error {
	var errs []error
	err := FailingTask()
	if err != nil {
		// We received an error but it is safe to continue
		// so we add it to our list of errors and continue
		errs = append(errs, err)
	}

	err = errors.Join(err, FailingSentinelTask())
	if err != nil {
		errs = append(errs, err)
	}
	_, err = Authenticate("admin", "wrong_password")
	if err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}
