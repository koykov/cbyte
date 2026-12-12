package cbyte

import "errors"

var (
	ErrInit     = errors.New("memory initialization error")
	ErrGrow     = errors.New("memory grow error")
	ErrOverflow = errors.New("memory overflow error")
)
