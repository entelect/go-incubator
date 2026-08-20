package main

import "errors"

var (
	ErrSomeSentinel      = errors.New("some sentinel error")
	ErrSomeOtherSentinel = errors.New("some other sentinel error")
)
