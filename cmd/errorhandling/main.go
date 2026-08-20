package main

import (
	"errors"
	"fmt"
	"log"
)

func main() {
	var err error
	// Example 1: Nothing special just a standard form of error handling
	err = ErrProducer()
	if err != nil {
		log.Printf("Standard error: %s\n", err.Error())
	}

	// Example 2: Bubbling up an error
	err = ErrBubbler()
	if err != nil {
		log.Printf("Bubbled error: %s\n", err.Error())
	}

	// Example 3: Wrapping an error
	err = ErrWrapper()
	if err != nil {
		log.Printf("Wrapped error: %s\n", err.Error())
	}

	// Example 4: Joining errors
	err = ErrJoiner()
	if err != nil {
		log.Printf("Joined error: %s\n", err.Error())
	}

	// Example 5: Adding information to errors. NOT RECOMMENDED
	err = ErrWrapperArgNotRecommended("Kevin was here")
	if err != nil {
		log.Printf("Not recommended information added: %s\n", err.Error())
	}

	// Example 6: Matching sentinel errors
	err = ErrSentinel()
	if err != nil {
		if errors.Is(err, ErrSomeSentinel) {
			log.Printf("Matched on Some Sentinel Error: %s\n", err.Error())
		} else if errors.Is(err, ErrSomeOtherSentinel) {
			log.Printf("Matched on Some Other Sentinel Error: %s\n", err.Error())
		} else {
			log.Printf("No match on sentinel errors: %s\n", err.Error())
		}
	}

	// Example 7: Matching on dynamic errors
	err = ErrDynamic("Kevin")
	if err != nil {
		if errors.Is(err, ErrCustom{Name: "Kevin"}) {
			log.Printf("Matched custom error: %s", err.Error())
		}

		var customErr ErrCustom
		if errors.As(err, &customErr) {
			log.Printf("Was a custom error and now we have direct access to the name: %s", customErr.Name)
		}
	}
}

func ErrProducer() error {
	return fmt.Errorf("some new error")
}

func ErrBubbler() error {
	if err := ErrProducer(); err != nil {
		return err
	}

	return nil
}

func ErrWrapper() error {
	if err := ErrProducer(); err != nil {
		return fmt.Errorf("some extra information: %w", err)
	}

	return nil
}

func ErrJoiner() error {
	if err := ErrProducer(); err != nil {
		return errors.Join(fmt.Errorf("some other error"), err)
	}

	return nil
}

func ErrWrapperArgNotRecommended(arg string) error {
	if err := ErrProducer(); err != nil {
		return fmt.Errorf("some extra information (%s): %w", arg, err)
	}

	return nil
}

func ErrSentinel() error {
	return ErrSomeSentinel
}

func ErrDynamic(name string) error {
	err := ErrCustom{Name: name}
	return err
}
